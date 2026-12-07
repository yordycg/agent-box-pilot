package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func greet(name string) string {
	if name == "" {
		name = "world"
	}
	return "hello, " + name
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("agent-box-pilot %s\n", version)
		fmt.Println("usage: agent-box-pilot <version|box|hello [name]>")
		return
	}
	switch os.Args[1] {
	case "box":
		fmt.Println("agent-box-pilot")
	case "version":
		fmt.Println(version)
	case "hello":
		name := ""
		if len(os.Args) > 2 {
			name = os.Args[2]
		}
		fmt.Println(greet(name))
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(2)
	}
}

func isPalindrome(s string) bool {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}
