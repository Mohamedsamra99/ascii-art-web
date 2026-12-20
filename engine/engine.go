package engine 

import (
	"fmt"
	"strings"
	"os"
)

func LoadBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	content := string(data)
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n") //Had to place it in a new variable because I can't convert a string into a slice of string. like in a cleaner way I can't change a variable with type string to a slice of string I have t create a new string

	return lines, nil

}

func GetCharLines(lines []string, ch rune) []string {
	start := (ch-32)*9 + 1
	return lines[start : start+8] //+8 instead of + 7 because :start+8 does not include the last thing it takes the one immediatly before it
}

func RenderLine(lines []string, input string) string {
	var sb strings.Builder
	for row := 0; row < 8; row++ {
		for _, ch := range input {
			charLines := GetCharLines(lines, ch)
			sb.WriteString(charLines[row])
		}
		sb.WriteString("\n")
	}
	result := sb.String()
	return result
}

func Render(lines []string, input string) string {
	var sb strings.Builder
	parts := strings.Split(input, "\\n")

	if strings.ReplaceAll(input, "\\n", "") == "" {
		parts = parts[1:]
	}

	for _, part := range parts {
		if part == "" {
			sb.WriteString("\n")
		} else {
			sb.WriteString(RenderLine(lines, part))
		}
	}
	result := sb.String()
	return result
}

func VerifyInput(input, banner string) error {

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