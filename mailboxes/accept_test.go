package mailboxes

import (
	"strings"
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
		Headers:      map[string][]string{"From": {"Ada <ada@example.com>"}, "Subject": {"Hi"}},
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
	if acceptHit(true, Located{Headers: map[string][]string{}}, Query{MessageID: "<wanted@example.com>"}) {
		t.Fatal("a message-id search hit with no header should not be kept")
	}
	if acceptHit(false, Located{Headers: map[string][]string{"From": {"other@example.com"}, "Subject": {"Hi"}}}, query) {
		t.Fatal("a different sender should not match")
	}
	if acceptHit(false, Located{Headers: map[string][]string{"From": {"Ada <ada@example.com>"}, "Subject": {"Other"}}}, query) {
		t.Fatal("a different subject should not match")
	}
	if acceptHit(false, Located{Headers: map[string][]string{"From": {"notada@example.com"}, "Subject": {"Hi"}}, InternalDate: time.Now()}, query) {
		t.Fatal("a sender that only contains the address should not match")
	}
	query.From = ""
	if acceptHit(false, stale, query) {
		t.Fatal("an empty sender should not match a subject fallback")
	}
	if messageIDMatches(map[string][]string{}, "  ") {
		t.Fatal("a blank message id matches nothing")
	}
	if fromMatches(map[string][]string{}, "") {
		t.Fatal("an empty sender matches nothing")
	}
	if !fromMatches(map[string][]string{"From": {"ada@example.com"}}, "ada@example.com") {
		t.Fatal("a bare from address should match")
	}
	if subjectMatches(map[string][]string{"Subject": {"Hi"}}, "  ") {
		t.Fatal("a blank subject matches nothing")
	}
	if _, err := readHeaders(strings.NewReader(strings.Repeat("a", maxHeaderBytes+1))); err != errHeaderTooLarge {
		t.Fatalf("oversized header: %v", err)
	}
	if headerValues(map[string][]string{"From": {"ada"}}, "Subject") != nil {
		t.Fatal("missing header")
	}
	if messageIDs("   ") != nil {
		t.Fatal("blank message id")
	}
}
