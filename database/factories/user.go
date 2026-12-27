package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	first := fake.FirstName()
	last := fake.LastName()
	return models.User{
		Name:            first + " " + last,
		FirstName:       &first,
		LastName:        &last,
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.RoleOwner,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
