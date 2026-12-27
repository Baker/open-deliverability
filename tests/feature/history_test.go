package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestHistoryEncryptionFollowsTheBrowserSecureContext(t *testing.T) {
	client := tests.New(t)

	client.Get("http://localhost/login").AssertOK().AssertSee(`"encryptHistory":true`)
	client.Get("http://192.168.1.108/login").AssertOK().AssertDontSee(`"encryptHistory":true`)

	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user).PasswordConfirmed()
	signedIn.Get("http://localhost/user/security").AssertOK().AssertSee(`"encryptHistory":true`)
	signedIn.Get("http://192.168.1.108/user/security").AssertOK().AssertDontSee(`"encryptHistory":true`)
}
