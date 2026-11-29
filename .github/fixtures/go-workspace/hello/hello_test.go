package hello

import "testing"

func TestWorld(t *testing.T) {
	if got := World(); got != "Hello, World" {
		t.Fatalf("World() = %q", got)
	}
}
