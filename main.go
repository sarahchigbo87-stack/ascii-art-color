package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		usage()
		return
	}

	var colorSpec string
	var substr string
	var text string
	banner := "standard"

	// Handle color flag
	if strings.HasPrefix(args[0], "--color=") {
		colorSpec = strings.TrimPrefix(args[0], "--color=")
		if colorSpec == "" {
			usage()
			return
		}

		if len(args) < 2 {
			usage()
			return
		}

		if len(args) == 2 {
			text = args[1]
		} else {
			substr = args[1]
			text = strings.Join(args[2:], " ")
		}
	} else {
		text = strings.Join(args, " ")
	}

	// Default color = white
	r, g, b := 255, 255, 255

	if colorSpec != "" {
		var err error
		r, g, b, err = parseColor(colorSpec)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return
		}
	}

	// Load banner file
	data, err := os.ReadFile(banner + ".txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading banner")
		return
	}

	font := strings.Split(string(data), "\n")

	render(text, substr, font, r, g, b)
}

func usage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]")
}

// ✅ CORRECT substring coloring logic
func render(text, substr string, font []string, r, g, b int) {
	start := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
	reset := "\x1b[0m"

	// Track which characters should be colored
	matches := make([]bool, len(text))

	if substr != "" {
		for i := 0; i <= len(text)-len(substr); i++ {
			if text[i:i+len(substr)] == substr {
				for j := 0; j < len(substr); j++ {
					matches[i+j] = true
				}
			}
		}
	}

	for row := 0; row < 8; row++ {
		for i := 0; i < len(text); i++ {
			char := text[i]

			if char == '\n' {
				fmt.Println()
				continue
			}

			index := (int(char) - 32) * 9 
			line := font[index+1+row]

			if substr == "" {
				fmt.Print(start + line + reset)
			} else if matches[i] {
				fmt.Print(start + line + reset)
			} else {
				fmt.Print(line)
			}
		}
		fmt.Println()
	}
}

// Color parser
func parseColor(s string) (int, int, int, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	// Named colors
	names := map[string][3]int{
		"black":   {0, 0, 0},
		"red":     {255, 0, 0},
		"green":   {0, 128, 0},
		"yellow":  {255, 255, 0},
		"blue":    {0, 0, 255},
		"magenta": {255, 0, 255},
		"cyan":    {0, 255, 255},
		"white":   {255, 255, 255},
		"orange":  {255, 165, 0},
		"purple":  {128, 0, 128},
		"gray":    {128, 128, 128},
	}

	if v, ok := names[s]; ok {
		return v[0], v[1], v[2], nil
	}

	// HEX (#RRGGBB or RRGGBB)
	if strings.HasPrefix(s, "#") {
		s = s[1:]
	}

	if len(s) == 6 {
		r, err1 := strconv.ParseUint(s[0:2], 16, 8)
		g, err2 := strconv.ParseUint(s[2:4], 16, 8)
		b, err3 := strconv.ParseUint(s[4:6], 16, 8)

		if err1 == nil && err2 == nil && err3 == nil {
			return int(r), int(g), int(b), nil
		}
	}

	// RGB format
	if strings.HasPrefix(s, "rgb(") && strings.HasSuffix(s, ")") {
		inner := s[4 : len(s)-1]
		parts := strings.Split(inner, ",")

		if len(parts) == 3 {
			r, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))

			if err1 == nil && err2 == nil && err3 == nil {
				if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
					return 0, 0, 0, errors.New("rgb values must be between 0 and 255")
				}
				return r, g, b, nil
			}
		}
	}

	return 0, 0, 0, fmt.Errorf("unsupported color format: %s", s)
}