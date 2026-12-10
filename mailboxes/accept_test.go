package mailboxes

import (
	"testing"
	"time"
)

func TestAcceptHitRejectsTheWrongMessageAndAnOldSubject(t *testing.T) {
	old := time.Now().Add(-2 * time.Hour)
	wrong := Located{
		Found:   true,
		Headers: map[string][]string{"Message-Id": {"<other@example.com>"}},
	}
	if acceptHit(true, wrong, Query{MessageID: "<wanted@example.com>"}) {
		t.Fatal("a different message id should not match")
	}

	right := Located{
		Found:   true,
		Headers: map[string][]string{"Message-Id": {"<wanted@example.com>"}},
	}
	if !acceptHit(true, right, Query{MessageID: "wanted@example.com"}) {
		t.Fatal("the same message id should match with or without brackets")
	}

	stale := Located{
		Found:        true,
		Headers:      map[string][]string{"From": {"Ada <ada@example.com>"}},
		InternalDate: old,
	}
	query := Query{Subject: "Hi", From: "ada@example.com", Since: time.Now().Add(-5 * time.Minute)}
	if acceptHit(false, stale, query) {
		t.Fatal("an older message with the same subject should not match")
	}
	stale.InternalDate = time.Now()
	if !acceptHit(false, stale, query) {
		t.Fatal("a recent message from the same sender should match")
	}
	if !acceptHit(true, Located{Headers: map[string][]string{}}, Query{MessageID: "<wanted@example.com>"}) {
		t.Fatal("a message-id search hit with no header should be kept")
	}
	if acceptHit(false, Located{Headers: map[string][]string{"From": {"other@example.com"}}}, query) {
		t.Fatal("a different sender should not match")
	}
	if messageIDMatches(map[string][]string{}, "  ") {
		t.Fatal("a blank message id matches nothing")
	}
	if !fromMatches(map[string][]string{}, "") {
		t.Fatal("an empty sender matches every message")
	}
	if headerValues(map[string][]string{"From": {"ada"}}, "Subject") != nil {
		t.Fatal("missing header")
	}
	if messageIDs("   ") != nil {
		t.Fatal("blank message id")
	}
}
