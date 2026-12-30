package mailboxes

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

const maxHeaderBytes = 256 << 10

var errHeaderTooLarge = errors.New("imap header is too large")

type IMAP struct{}

// clientTLS builds the TLS config for a mailbox connection. Tests replace it
// to trust a local certificate.
var clientTLS = func(host string) *tls.Config {
	return &tls.Config{ServerName: host}
}

func (IMAP) Ping(ctx context.Context, account Account) error {
	conn, err := dial(ctx, account)
	if err != nil {
		return err
	}
	defer conn.Logout()

	return conn.Login(account.Username, account.Password)
}

func (IMAP) Find(ctx context.Context, account Account, query Query) (Located, error) {
	if err := ctx.Err(); err != nil {
		return Located{}, err
	}

	conn, err := dial(ctx, account)
	if err != nil {
		return Located{}, err
	}
	defer conn.Logout()

	if err := conn.Login(account.Username, account.Password); err != nil {
		return Located{}, err
	}

	var searched bool
	var lastErr error
	for _, entry := range orderedFolders(account.Folders) {
		if err := ctx.Err(); err != nil {
			return Located{}, err
		}
		hint, name := entry[0], entry[1]
		if _, err := conn.Select(name, true); err != nil {
			lastErr = err
			continue
		}
		searched = true

		located, found, err := searchFolder(conn, hint, name, query)
		if err != nil {
			return Located{}, err
		}
		if found {
			return located, nil
		}
	}
	if !searched && lastErr != nil {
		return Located{}, lastErr
	}
	return Located{}, nil
}

func dial(ctx context.Context, account Account) (*client.Client, error) {
	addr := net.JoinHostPort(account.Host, strconv.Itoa(account.Port))
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tlsConfig := clientTLS(account.Host)

	var (
		conn *client.Client
		err  error
	)
	switch account.Encryption {
	case "none":
		netConn, dialErr := dialer.DialContext(ctx, "tcp", addr)
		if dialErr != nil {
			return nil, dialErr
		}
		conn, err = client.New(netConn)
	case "starttls":
		netConn, dialErr := dialer.DialContext(ctx, "tcp", addr)
		if dialErr != nil {
			return nil, dialErr
		}
		conn, err = client.New(netConn)
		if err != nil {
			return nil, err
		}
		if err = conn.StartTLS(tlsConfig); err != nil {
			conn.Terminate()
			return nil, err
		}
	default:
		netConn, dialErr := tls.DialWithDialer(dialer, "tcp", addr, tlsConfig)
		if dialErr != nil {
			return nil, dialErr
		}
		conn, err = client.New(netConn)
	}
	if err != nil {
		return nil, err
	}
	conn.Timeout = 20 * time.Second
	return conn, nil
}

func searchFolder(conn *client.Client, hint, folder string, query Query) (Located, bool, error) {
	ids, err := searchIDs(conn, "Message-ID", messageIDs(query.MessageID), time.Time{})
	if err != nil {
		return Located{}, false, err
	}
	byMessageID := len(ids) > 0
	if !byMessageID && query.Subject != "" {
		ids, err = searchIDs(conn, "Subject", []string{query.Subject}, query.Since)
		if err != nil {
			return Located{}, false, err
		}
	}
	for _, id := range ids {
		located, ok, err := fetchOne(conn, id, hint, folder)
		if err != nil {
			return Located{}, false, err
		}
		if !ok {
			continue
		}
		if acceptHit(byMessageID, located, query) {
			return located, true, nil
		}
	}
	return Located{}, false, nil
}

func searchIDs(conn *client.Client, header string, values []string, since time.Time) ([]uint32, error) {
	var ids []uint32
	for _, value := range values {
		if value == "" {
			continue
		}
		criteria := imap.NewSearchCriteria()
		criteria.Header.Add(header, value)
		if !since.IsZero() {
			criteria.Since = since.UTC()
		}
		found, err := conn.Search(criteria)
		if err != nil {
			return nil, err
		}
		ids = append(ids, found...)
		if len(ids) > 0 {
			return ids, nil
		}
	}
	return ids, nil
}

func fetchOne(conn *client.Client, id uint32, hint, folder string) (Located, bool, error) {
	seq := new(imap.SeqSet)
	seq.AddNum(id)
	section := &imap.BodySectionName{Peek: true}
	section.Specifier = imap.HeaderSpecifier
	items := []imap.FetchItem{imap.FetchFlags, imap.FetchInternalDate, imap.FetchRFC822Size, section.FetchItem()}

	messages := make(chan *imap.Message, 1)
	done := make(chan error, 1)
	go func() {
		done <- conn.Fetch(seq, items, messages)
	}()

	var msg *imap.Message
	for fetched := range messages {
		msg = fetched
	}
	if err := <-done; err != nil {
		return Located{}, false, err
	}
	if msg == nil {
		return Located{}, false, nil
	}

	headers, err := readHeaders(msg.GetBody(section))
	if err != nil {
		return Located{}, false, err
	}

	when := msg.InternalDate
	return Located{
		Found:        true,
		Folder:       folder,
		Hint:         hint,
		Headers:      headers,
		Flags:        msg.Flags,
		Size:         msg.Size,
		InternalDate: when,
	}, true, nil
}

func readHeaders(body io.Reader) (map[string][]string, error) {
	if body == nil {
		return map[string][]string{}, nil
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxHeaderBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxHeaderBytes {
		return nil, errHeaderTooLarge
	}
	parsed, err := mail.ReadMessage(strings.NewReader(string(raw) + "\r\n"))
	if err != nil {
		return map[string][]string{}, nil
	}
	headers := map[string][]string{}
	for key, values := range parsed.Header {
		headers[key] = append([]string(nil), values...)
	}
	return headers, nil
}

func messageIDs(id string) []string {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	bare := strings.Trim(id, "<>")
	return []string{id, "<" + bare + ">", bare}
}

func acceptHit(byMessageID bool, located Located, query Query) bool {
	if byMessageID {
		return messageIDMatches(located.Headers, query.MessageID)
	}
	if query.Subject == "" || !subjectMatches(located.Headers, query.Subject) {
		return false
	}
	if query.From == "" || !fromMatches(located.Headers, query.From) {
		return false
	}
	if !query.Since.IsZero() && !located.InternalDate.IsZero() && located.InternalDate.Before(query.Since) {
		return false
	}
	return true
}

func subjectMatches(headers map[string][]string, subject string) bool {
	want := strings.TrimSpace(subject)
	if want == "" {
		return false
	}
	for _, value := range headerValues(headers, "Subject") {
		if strings.TrimSpace(value) == want {
			return true
		}
	}
	return false
}

func messageIDMatches(headers map[string][]string, id string) bool {
	want := strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>"))
	if want == "" {
		return false
	}
	for _, value := range headerValues(headers, "Message-Id") {
		if strings.EqualFold(strings.Trim(strings.TrimSpace(value), "<>"), want) {
			return true
		}
	}
	return false
}

func fromMatches(headers map[string][]string, from string) bool {
	from = strings.ToLower(strings.TrimSpace(from))
	if from == "" {
		return false
	}
	for _, value := range headerValues(headers, "From") {
		parsed, err := mail.ParseAddress(value)
		if err == nil && strings.EqualFold(parsed.Address, from) {
			return true
		}
		if strings.EqualFold(strings.TrimSpace(value), from) {
			return true
		}
	}
	return false
}

func headerValues(headers map[string][]string, key string) []string {
	for name, values := range headers {
		if strings.EqualFold(name, key) {
			return values
		}
	}
	return nil
}
