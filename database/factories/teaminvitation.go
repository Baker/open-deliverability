package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var TeamInvitation = factory.New(func(fake *factory.Faker) models.TeamInvitation {
	return models.TeamInvitation{
		Email:     fake.Unique().Email(),
		Role:      models.RoleMember,
		Token:     fake.UUID(),
		ExpiresAt: fake.Now().AddDate(0, 0, 7),
	}
})
