package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting("Ana"); got != "Hello, Ana from Tidegate CI" {
		t.Fatalf("got %q", got)
	}
}
