package two

import "testing"

func TestName(t *testing.T) {
	if got := Name(); got != "two" {
		t.Fatalf("Name() = %q", got)
	}
}
