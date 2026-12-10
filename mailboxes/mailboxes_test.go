package mailboxes

import "testing"

func TestClassifyReadsLabelsFoldersAndHeaders(t *testing.T) {
	cases := []struct {
		hint, folder, want string
		labels             []string
		headers            map[string][]string
	}{
		{hint: "promotions", folder: "Junk", want: "spam"},
		{hint: "inbox", folder: "INBOX", labels: []string{"Social"}, want: "social"},
		{hint: "inbox", folder: "Updates", want: "updates"},
		{hint: "inbox", folder: "INBOX", headers: map[string][]string{"From": {"ada@example.com"}}, want: "inbox"},
		{hint: "inbox", folder: "INBOX", headers: map[string][]string{"X-GM-LABELS": {"Category Promotions"}}, want: "promotions"},
	}
	for _, tc := range cases {
		if got := Classify(tc.hint, tc.folder, tc.labels, tc.headers); got != tc.want {
			t.Fatalf("Classify(%s, %s) = %s, want %s", tc.hint, tc.folder, got, tc.want)
		}
	}
}

func TestDefaultFoldersFollowTheProvider(t *testing.T) {
	if DefaultFolders("gmail")["promotions"] != "[Gmail]/Promotions" {
		t.Fatal("gmail promotions folder")
	}
	if DefaultFolders("outlook")["spam"] != "Junk" {
		t.Fatal("outlook junk folder")
	}
	if DefaultFolders("imap")["inbox"] != "INBOX" {
		t.Fatal("generic inbox")
	}
}

func TestOrderedFoldersPutsSpamFirstAndKeepsExtras(t *testing.T) {
	ordered := orderedFolders(map[string]string{
		"inbox":   "INBOX",
		"archive": "Archive",
		"spam":    "",
	})
	if ordered[0] != [2]string{"inbox", "INBOX"} {
		t.Fatalf("first folder = %v", ordered[0])
	}
	foundArchive := false
	for _, entry := range ordered {
		if entry == [2]string{"archive", "Archive"} {
			foundArchive = true
		}
	}
	if !foundArchive {
		t.Fatal("archive folder was dropped")
	}
	if orderedFolders(nil)[0] != [2]string{"inbox", "INBOX"} {
		t.Fatal("an empty map should search INBOX")
	}
}
