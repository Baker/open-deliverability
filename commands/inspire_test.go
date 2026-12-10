package commands

import "testing"

func TestInspireDescribesItself(t *testing.T) {
	cmd := Inspire{}
	if cmd.Description() != "Display an inspiring quote" {
		t.Fatalf("description = %q", cmd.Description())
	}
}
