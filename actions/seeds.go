package actions

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mailboxes"
	"app/models"
	"app/services"
)

type InboundMessage struct {
	From                  string
	To                    []string
	Subject               string
	MessageID             string
	ReceivedAt            time.Time
	Headers               map[string][]string
	AuthenticationResults map[string]any
	TextBody              string
	HTMLBody              string
}

type PollOutcome int

const (
	PollDone PollOutcome = iota
	PollLater
)

const (
	maxOpenSeedTests    = 50
	maxSeedTestsPerHour = 30
	maxSeedSubjectRunes = 998
	maxSeedFromRunes    = 320
	maxSeedHeaderNames  = 100
	maxSeedHeaderValues = 20
	maxSeedHeaderRunes  = 2000
	seedTimestampPast   = 2 * time.Hour
	seedTimestampFuture = 15 * time.Minute
)

var ErrSeedTestLimit = errors.New("seed test limit reached")

func OpenSeedTest(ctx context.Context, message InboundMessage) (models.SeedTest, []models.SeedPlacement, bool, error) {
	address, err := matchTrigger(ctx, message.To)
	if err != nil || address == nil {
		return models.SeedTest{}, nil, false, err
	}

	existing, err := model.Query[models.SeedTest]().
		WhereEq("seed_address_id", address.ID).
		WhereEq("message_id", message.MessageID).
		First(ctx)
	if err == nil {
		pending, pendingErr := pendingPlacements(ctx, existing.ID)
		return existing, pending, false, pendingErr
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, nil, false, err
	}

	now := date.Now(ctx)
	received := clampReceivedAt(message.ReceivedAt, now)
	headers := clipHeaders(message.Headers)
	auth := message.AuthenticationResults
	if auth == nil {
		auth = map[string]any{}
	}
	preview := previewText(message.TextBody)
	diag := BuildSeedDiagnostics(message.From, message.TextBody, message.HTMLBody)
	AttachSeedSendingIP(&diag, auth)
	diagnostics := db.NewJSON(diag)

	test := models.SeedTest{
		TeamID:                address.TeamID,
		SeedAddressID:         address.ID,
		MessageID:             message.MessageID,
		FromAddress:           clipRunes(message.From, maxSeedFromRunes),
		Subject:               clipRunes(message.Subject, maxSeedSubjectRunes),
		ReceivedAt:            received,
		Headers:               db.NewJSON(headers),
		AuthenticationResults: db.NewJSON(auth),
		TextPreview:           preview,
		Diagnostics:           &diagnostics,
		Status:                "open",
	}
	placements, err := db.TransactionValue(ctx, func(ctx context.Context) ([]models.SeedPlacement, error) {
		current, err := model.Query[models.SeedAddress]().
			WhereEq("id", address.ID).
			WhereEq("active", true).
			First(ctx)
		if err != nil {
			return nil, err
		}
		if err := seedTestAllowed(ctx, current.TeamID, current.ID, now); err != nil {
			return nil, err
		}
		inboxes, err := model.Query[models.SeedInbox]().WhereEq("active", true).Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(inboxes) == 0 {
			test.Status = "complete"
		}
		if err := model.Create(ctx, &test); err != nil {
			return nil, err
		}
		placements := make([]models.SeedPlacement, 0, len(inboxes))
		for _, inbox := range inboxes {
			placement := models.SeedPlacement{
				SeedTestID:  test.ID,
				SeedInboxID: inbox.ID,
				Status:      "pending",
				Metadata:    db.NewJSON(models.PlacementMetadata{}),
				Headers:     db.NewJSON(map[string][]string{}),
			}
			if err := model.Create(ctx, &placement); err != nil {
				return nil, err
			}
			placements = append(placements, placement)
		}
		return placements, nil
	})
	if err != nil {
		return models.SeedTest{}, nil, false, err
	}

	return test, placements, true, nil
}

func pendingPlacements(ctx context.Context, testID int64) ([]models.SeedPlacement, error) {
	return model.Query[models.SeedPlacement]().
		WhereEq("seed_test_id", testID).
		WhereEq("status", "pending").
		OrderBy("id").
		Get(ctx)
}

func PollPlacement(ctx context.Context, placement *models.SeedPlacement) (PollOutcome, error) {
	if placement.Status != "pending" {
		return PollDone, nil
	}

	test, err := model.Find[models.SeedTest](ctx, placement.SeedTestID)
	if err != nil {
		return PollDone, err
	}
	inbox, err := model.Find[models.SeedInbox](ctx, placement.SeedInboxID)
	if err != nil {
		return PollDone, err
	}

	deadline := placement.CreatedAt.Add(services.From(ctx).PollFor)
	located, err := services.From(ctx).Mailboxes.Find(ctx, mailboxes.Account{
		Host:       inbox.Host,
		Port:       inbox.Port,
		Encryption: inbox.Encryption,
		Username:   inbox.Username,
		Password:   inbox.Password.Value,
		Folders:    inbox.Folders.V,
	}, mailboxes.Query{
		MessageID: test.MessageID,
		Subject:   test.Subject,
		From:      test.FromAddress,
		Since:     test.ReceivedAt.Add(-5 * time.Minute),
	})
	now := date.Now(ctx)
	if err != nil {
		if !now.Before(deadline) {
			if err := finishPending(ctx, placement, "error", now); err != nil {
				return PollDone, err
			}
			return PollDone, finishTest(ctx, &test)
		}
		return PollLater, nil
	}
	if !located.Found {
		if !now.Before(deadline) {
			if err := finishPending(ctx, placement, "missing", now); err != nil {
				return PollDone, err
			}
			return PollDone, finishTest(ctx, &test)
		}
		return PollLater, nil
	}

	folder := located.Folder
	placement.Status = mailboxes.Classify(located.Hint, located.Folder, located.Labels, located.Headers)
	placement.Folder = &folder
	placement.Headers = db.NewJSON(located.Headers)
	meta := models.PlacementMetadata{Flags: located.Flags, Labels: located.Labels, Size: located.Size}
	if !located.InternalDate.IsZero() {
		when := located.InternalDate
		meta.InternalDate = &when
	}
	placement.Metadata = db.NewJSON(meta)
	placement.CheckedAt = &now
	updated, err := db.Table("seed_placements").
		WhereEq("id", placement.ID).
		WhereEq("status", "pending").
		Update(ctx, db.Values{
			"status":     placement.Status,
			"folder":     folder,
			"headers":    placement.Headers,
			"metadata":   placement.Metadata,
			"checked_at": now,
			"updated_at": now,
		})
	if err != nil {
		return PollDone, err
	}
	if updated == 0 {
		return PollDone, nil
	}
	return PollDone, finishTest(ctx, &test)
}

func finishPending(ctx context.Context, placement *models.SeedPlacement, status string, now time.Time) error {
	updated, err := db.Table("seed_placements").
		WhereEq("id", placement.ID).
		WhereEq("status", "pending").
		Update(ctx, db.Values{
			"status":     status,
			"checked_at": now,
			"updated_at": now,
		})
	if err != nil {
		return err
	}
	if updated == 0 {
		return nil
	}
	placement.Status = status
	placement.CheckedAt = &now
	return nil
}

func finishTest(ctx context.Context, test *models.SeedTest) error {
	pending, err := model.Query[models.SeedPlacement]().
		WhereEq("seed_test_id", test.ID).
		WhereEq("status", "pending").
		Count(ctx)
	if err != nil {
		return err
	}
	if pending > 0 {
		return nil
	}
	return model.Update(ctx, test, db.Values{"status": "complete"})
}

func matchTrigger(ctx context.Context, recipients []string) (*models.SeedAddress, error) {
	for _, recipient := range recipients {
		recipient = strings.ToLower(strings.TrimSpace(recipient))
		if recipient == "" {
			continue
		}
		address, err := model.Query[models.SeedAddress]().
			WhereEq("address", recipient).
			WhereEq("active", true).
			First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return &address, nil
	}
	return nil, nil
}

func seedTestAllowed(ctx context.Context, teamID, addressID int64, now time.Time) error {
	open, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("status", "open").
		Count(ctx)
	if err != nil {
		return err
	}
	if open >= maxOpenSeedTests {
		return ErrSeedTestLimit
	}
	recent, err := model.Query[models.SeedTest]().
		WhereEq("seed_address_id", addressID).
		Where("created_at", ">=", now.Add(-time.Hour)).
		Count(ctx)
	if err != nil {
		return err
	}
	if recent >= maxSeedTestsPerHour {
		return ErrSeedTestLimit
	}
	return nil
}

func clampReceivedAt(received, now time.Time) time.Time {
	if received.IsZero() || received.Before(now.Add(-seedTimestampPast)) || received.After(now.Add(seedTimestampFuture)) {
		return now
	}
	return received
}

func clipHeaders(headers map[string][]string) map[string][]string {
	clipped := map[string][]string{}
	if headers == nil {
		return clipped
	}
	names := 0
	for key, values := range headers {
		if names >= maxSeedHeaderNames {
			break
		}
		names++
		kept := make([]string, 0, len(values))
		for i, value := range values {
			if i >= maxSeedHeaderValues {
				break
			}
			kept = append(kept, clipRunes(value, maxSeedHeaderRunes))
		}
		clipped[clipRunes(key, 200)] = kept
	}
	return clipped
}

func clipRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return text
}

func previewText(text string) *string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	runes := []rune(text)
	if len(runes) > 2000 {
		text = string(runes[:2000])
	}
	if !utf8.ValidString(text) {
		return nil
	}
	return &text
}
