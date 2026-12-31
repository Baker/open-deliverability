package actions

import (
	"context"
	"errors"
)

type listingAlertSendFailKey struct{}

// WithListingAlertSendFail marks ctx so NotifyListingEvents fails while sending mail. Tests only.
func WithListingAlertSendFail(ctx context.Context) context.Context {
	return context.WithValue(ctx, listingAlertSendFailKey{}, true)
}

func listingAlertSendShouldFail(ctx context.Context) bool {
	v, _ := ctx.Value(listingAlertSendFailKey{}).(bool)
	return v
}

var errListingAlertSendFail = errors.New("listing alert send failed (test)")

// ListingAlertSendFailError is the error returned when [WithListingAlertSendFail] is active.
func ListingAlertSendFailError() error {
	return errListingAlertSendFail
}

func listingAlertSendFailErr() error {
	return errListingAlertSendFail
}
