package factories

import (
	"testing"
	"time"

	"app/models"
)

func TestUnverifiedClearsTheTimestamp(t *testing.T) {
	now := time.Now()
	user := models.User{EmailVerifiedAt: &now}
	Unverified(nil, &user)
	if user.EmailVerifiedAt != nil {
		t.Fatal("expected the verification time to be cleared")
	}
}
