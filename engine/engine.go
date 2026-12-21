package engine

import (
	"fmt"
	"strings"
	"embed"
)

//go:embed standard.txt shadow.txt thinkertoy.txt
var files embed.FS

func Generate(input, banner string) (string, error) {

	err := verifyInput(input, banner)
	if err != nil {
		return "", err
	}

	lines, err := loadBanner(banner + ".txt")
	if err != nil {
		return "", err
	}

	art := render(lines, input)

	return art, nil

}

func loadBanner(filename string) ([]string, error) {
	data, err := files.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	content := string(data)
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n") //Had to place it in a new variable because I can't convert a string into a slice of string. like in a cleaner way I can't change a variable with type string to a slice of string I have t create a new string

	return lines, nil

}

func getCharLines(lines []string, ch rune) []string {
	start := (ch-32)*9 + 1
	return lines[start : start+8] //+8 instead of + 7 because :start+8 does not include the last thing it takes the one immediatly before it
}

func renderLine(lines []string, input string) string {
	var sb strings.Builder
	for row := 0; row < 8; row++ {
		for _, ch := range input {
			charLines := getCharLines(lines, ch)
			sb.WriteString(charLines[row])
		}
		sb.WriteString("\n")
	}
	result := sb.String()
	return result
}

func render(lines []string, input string) string {
	var sb strings.Builder
	parts := strings.Split(input, "\\n")

	if strings.ReplaceAll(input, "\\n", "") == "" {
		parts = parts[1:]
	}

	for _, part := range parts {
		if part == "" {
			sb.WriteString("\n")
		} else {
			sb.WriteString(renderLine(lines, part))
		}
	}
	result := sb.String()
	return result
}

func verifyInput(input, banner string) error {

	for _, ch := range input {
		if ch < 32 || ch > 126 {
			return fmt.Errorf("Error: invalid character %q (only printable ASCII is allowed)", ch)
		}
	}

	if banner != "standard" && banner != "thinkertoy" && banner != "shadow" {
		return fmt.Errorf("Error: unknown banner %q (choose standard, shadow or thinkertoy)", banner)
	}
	return nil
}
