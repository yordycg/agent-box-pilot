package main

import "testing"

func TestGreet(t *testing.T) {
	cases := map[string]string{
		"":      "hello, world",
		"box":   "hello, box",
		"nodo1": "hello, nodo1",
	}
	for in, want := range cases {
		if got := greet(in); got != want {
			t.Errorf("greet(%q) = %q, want %q", in, got, want)
		}
	}
}
