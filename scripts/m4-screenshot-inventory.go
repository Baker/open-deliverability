//go:build ignore

// Print expected visible copy for each M4 desktop screenshot (for PR review).
package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

func main() {
	out, err := exec.Command("go", "run", "scripts/m4-reverse-dns-seeds.go").Output()
	if err != nil {
		panic(err)
	}
	type scene struct {
		File string                   `json:"file"`
		IP   struct{ Address string } `json:"ip"`
		Row  json.RawMessage          `json:"row"`
	}
	var scenes []scene
	if err := json.Unmarshal(out, &scenes); err != nil {
		panic(err)
	}
	static := map[string]string{
		"before-parent-desktop.png": "Parent branch IP list (no per-IP Reverse DNS section on this page).",
		"never-checked-desktop.png": "No reverse DNS check yet. Choose Check now to run one.",
	}
	for _, s := range scenes {
		file := s.File + "-desktop.png"
		if s.Row == nil {
			fmt.Printf("**%s** — %s\n", file, static[file])
			continue
		}
		var stored models.IPReverseDNSResult
		if err := json.Unmarshal(s.Row, &stored); err != nil {
			panic(err)
		}
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		var b strings.Builder
		fmt.Fprintf(&b, "Badge: %q. ", view.Label)
		if view.Detail != "" {
			fmt.Fprintf(&b, "Detail: %q. ", trim(view.Detail, 220))
		}
		if view.PartialNote != "" {
			fmt.Fprintf(&b, "Partial note: %q. ", trim(view.PartialNote, 220))
		}
		if len(view.PtrLines) > 0 {
			fmt.Fprintf(&b, "PTR line example: %q.", view.PtrLines[0].Detail)
			if len(view.PtrLines) > 1 {
				fmt.Fprintf(&b, " (+%d more)", len(view.PtrLines)-1)
			}
		}
		if s.File == "ipv4-mapped-confirmed" {
			b.WriteString(fmt.Sprintf(" Page title shows %s (unmapped IPv4).", models.DisplayMonitorAddress(s.IP.Address)))
		}
		fmt.Printf("**%s** — %s\n", file, b.String())
	}
}

func trim(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
