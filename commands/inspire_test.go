package commands

import "testing"

func TestCommandsDescribeThemselves(t *testing.T) {
	if (&ExportBlocklists{}).Description() != "Write the blocklists from the database into the seeder" {
		t.Fatal("export description")
	}
	if (&DevUsers{}).Description() != "Create the local admin and a regular user" {
		t.Fatal("dev users description")
	}
	if (&DevPlacementS1Demo{}).Description() == "" {
		t.Fatal("dev placement s1 demo description")
	}
}

func TestInspireDescribesItself(t *testing.T) {
	cmd := Inspire{}
	if cmd.Description() != "Display an inspiring quote" {
		t.Fatalf("description = %q", cmd.Description())
	}
}
