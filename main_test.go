package main

import "testing"

func TestReverse(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"ascii", "hello", "olleh"},
		{"palindrome", "racecar", "racecar"},
		{"unicode", "héllo", "olléh"},
		{"multibyte", "日本語", "語本日"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reverse(tc.in); got != tc.want {
				t.Errorf("reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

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

func TestIsPalindrome(t *testing.T) {
	cases := map[string]bool{"": true, "a": true, "ana": true, "ab": false, "añeña": true}
	for in, want := range cases {
		if got := isPalindrome(in); got != want {
			t.Fatalf("isPalindrome(%q)=%v, want %v", in, got, want)
		}
	}
}
