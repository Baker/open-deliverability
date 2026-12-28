package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

type TeamInvitation struct {
	TeamName string
	Role     string
	URL      string
}

func (m TeamInvitation) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Join %s on Open Deliverability", m.TeamName),
		View:    "mails.team-invitation",
		Data:    m,
	}
}
