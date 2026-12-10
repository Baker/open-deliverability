package mailboxes

import (
	"context"
	"strings"
	"time"
)

type Account struct {
	Host       string
	Port       int
	Encryption string
	Username   string
	Password   string
	Folders    map[string]string
}

type Query struct {
	MessageID string
	Subject   string
	From      string
	Since     time.Time
}

type Located struct {
	Found        bool
	Folder       string
	Hint         string
	Headers      map[string][]string
	Flags        []string
	Labels       []string
	Size         uint32
	InternalDate time.Time
}

type Reader interface {
	Find(ctx context.Context, account Account, query Query) (Located, error)
	Ping(ctx context.Context, account Account) error
}

func Classify(hint, folder string, labels []string, headers map[string][]string) string {
	parts := []string{hint, folder}
	parts = append(parts, labels...)
	if headers != nil {
		for key, values := range headers {
			if strings.EqualFold(key, "X-GM-LABELS") {
				parts = append(parts, values...)
			}
		}
	}

	blob := strings.ToLower(strings.Join(parts, " "))
	switch {
	case containsAny(blob, "spam", "junk"):
		return "spam"
	case strings.Contains(blob, "promotion"):
		return "promotions"
	case strings.Contains(blob, "social"):
		return "social"
	case strings.Contains(blob, "update"):
		return "updates"
	default:
		return "inbox"
	}
}

func containsAny(blob string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(blob, word) {
			return true
		}
	}
	return false
}

func DefaultFolders(provider string) map[string]string {
	switch provider {
	case "gmail":
		return map[string]string{
			"inbox":      "INBOX",
			"promotions": "[Gmail]/Promotions",
			"social":     "[Gmail]/Social",
			"updates":    "[Gmail]/Updates",
			"spam":       "[Gmail]/Spam",
		}
	case "outlook":
		return map[string]string{
			"inbox": "Inbox",
			"spam":  "Junk",
		}
	default:
		return map[string]string{
			"inbox": "INBOX",
			"spam":  "Junk",
		}
	}
}

func orderedFolders(folders map[string]string) [][2]string {
	seen := map[string]bool{}
	out := make([][2]string, 0, len(folders))
	for _, key := range []string{"spam", "promotions", "social", "updates", "inbox"} {
		if name := folders[key]; name != "" {
			out = append(out, [2]string{key, name})
			seen[key] = true
		}
	}
	for key, name := range folders {
		if !seen[key] && name != "" {
			out = append(out, [2]string{key, name})
		}
	}
	if len(out) == 0 {
		out = append(out, [2]string{"inbox", "INBOX"})
	}
	return out
}
