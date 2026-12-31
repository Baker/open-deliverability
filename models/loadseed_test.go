package models_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestM4ScreenshotSeedRowsRenderView(t *testing.T) {
	out, err := exec.Command("go", "run", "../scripts/m4-reverse-dns-seeds.go").Output()
	if err != nil {
		t.Fatal(err)
	}
	type scene struct {
		File string          `json:"file"`
		Row  json.RawMessage `json:"row"`
	}
	var scenes []scene
	if err := json.Unmarshal(out, &scenes); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"partial-truncated-confirmed", "partial-truncated-error", "mismatch", "legacy-forward-missing-outcome"} {
		var raw json.RawMessage
		for _, s := range scenes {
			if s.File == want {
				raw = s.Row
				break
			}
		}
		if raw == nil {
			t.Fatalf("missing scene %s", want)
		}
		var stored models.IPReverseDNSResult
		if err := json.Unmarshal(raw, &stored); err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if strings.Contains(want, "partial") {
			if len(view.PartialCheckedNames) == 0 || !stored.Truncated {
				t.Fatalf("%s partial_checked=%#v truncated=%v", want, view.PartialCheckedNames, stored.Truncated)
			}
		}
		if len(view.PtrLines) == 0 {
			t.Fatalf("%s: empty ptr_lines forwards=%d", want, len(stored.Forwards))
		}
	}
}
