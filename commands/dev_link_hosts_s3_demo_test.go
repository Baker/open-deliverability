package commands

import "testing"

func TestDevLinkHostsS3DemoMeta(t *testing.T) {
	var c DevLinkHostsS3Demo
	if c.Name() != "dev:link-hosts-s3-demo" {
		t.Fatalf("name = %q", c.Name())
	}
	if c.Description() == "" {
		t.Fatal("description empty")
	}
}
