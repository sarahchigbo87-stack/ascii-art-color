package main

import (
	"fmt"
	"testing"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"red", "255,0,0"},
		{"#00ff00", "0,255,0"},
		{"0000ff", "0,0,255"},
		{"rgb(12,34,56)", "12,34,56"},
	}

	for _, tt := range tests {
		r, g, b, err := parseColor(tt.in)
		if err != nil {
			t.Fatalf("parseColor(%q) error: %v", tt.in, err)
		}

		got := fmt.Sprintf("%d,%d,%d", r, g, b)
		if got != tt.want {
			t.Fatalf("got %s want %s", got, tt.want)
		}
	}
}