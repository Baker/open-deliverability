package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var TeamMembership = factory.New(func(fake *factory.Faker) models.TeamMembership {
	return models.TeamMembership{Role: models.RoleOwner}
})
