package actions

import (
	"context"

	"go.laravel.com/mail"

	"app/mails"
	"app/models"
)

func defaultSendListingAlertDigest(ctx context.Context, user models.User, digest mails.ListingAlertDigest) error {
	return mail.To(user).Send(ctx, digest)
}

var sendListingAlertDigest = defaultSendListingAlertDigest
