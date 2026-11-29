package one

import "testing"

func TestName(t *testing.T) {
	if got := Name(); got != "one" {
		t.Fatalf("Name() = %q", got)
	}
}
