package main

import "testing"

func TestRedCheck(t *testing.T) {
	if 1 != 2 {
		t.Fatal("red check: this test must fail")
	}
}
