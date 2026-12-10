package rules

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/validation"
)

var domainName = regexp.MustCompile(`(?i)^([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,}$`)

type Domain struct{}

func (Domain) Validate(_ context.Context, field validation.Field) error {
	if !domainName.MatchString(strings.Trim(field.String(), ".")) {
		return field.Fail("The :attribute must be a domain name.")
	}
	return nil
}
