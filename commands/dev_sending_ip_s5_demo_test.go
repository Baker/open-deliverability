package commands

import "testing"

func TestDevSendingIPS5DemoMeta(t *testing.T) {
	var c DevSendingIPS5Demo
	if c.Name() != "dev:sending-ip-s5-demo" {
		t.Fatalf("name = %q", c.Name())
	}
	if c.Description() == "" {
		t.Fatal("description empty")
	}
}
