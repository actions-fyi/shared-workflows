package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("Go"); got != "Hello, Go" {
		t.Fatalf("Hello(%q) = %q", "Go", got)
	}
}
