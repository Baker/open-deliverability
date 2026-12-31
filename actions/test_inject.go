package actions

import (
	"context"
	"errors"
	"os"
	"strings"

	"go.laravel.com/config"
)

type listingSyncFailKey struct{}
type listingAlertSendFailKey struct{}

func listingSyncShouldFail(ctx context.Context) bool {
	if v, _ := ctx.Value(listingSyncFailKey{}).(bool); v {
		return true
	}
	if config.From(ctx).App.Env == "testing" && os.Getenv("OD_LISTING_SYNC_FAIL") != "" {
		return true
	}
	return false
}

func listingAlertSendShouldFail(ctx context.Context) bool {
	if v, _ := ctx.Value(listingAlertSendFailKey{}).(bool); v {
		return true
	}
	if config.From(ctx).App.Env == "testing" && os.Getenv("OD_LISTING_ALERT_SEND_FAIL") != "" {
		return true
	}
	return false
}

var errListingAlertSendFail = errors.New("listing alert send failed (test)")

func listingAlertSendFailErr() error {
	return errListingAlertSendFail
}

func listingAlertRecipientShouldFail(ctx context.Context, email string) bool {
	if config.From(ctx).App.Env != "testing" {
		return false
	}
	fail := os.Getenv("OD_LISTING_ALERT_FAIL_RECIPIENT")
	return fail != "" && strings.EqualFold(fail, email)
}

var errListingAlertRecipientFail = errors.New("listing alert recipient send failed (test)")

func listingAlertRecipientFailErr() error {
	return errListingAlertRecipientFail
}
