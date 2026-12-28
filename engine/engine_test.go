package engine

import (
	"slices"
	"strings"
	"testing"
)

var fakeLines = []string{"", "sp1", "sp2", "sp3", "sp4", "sp5", "sp6", "sp7", "sp8", "", "ex1", "ex2", "ex3", "ex4", "ex5", "ex6", "ex7", "ex8"}

func TestVerifyInput(t *testing.T) {
	tests := []struct {
		input   string
		banner  string
		wantErr bool
	}{
		{"Hello", "standard", false},
		{"Hello", "shadow", false},
		{"Hello", "thinkertoy", false},
		{"Hello", "banana", true},
		{"é", "standard", true},
		{string(rune(31)), "shadow", true},
		{" ", "thinkertoy", false},
		{"~", "standard", false},
		{string(rune(127)), "shadow", true},
		{"", "thinkertoy", false},
	}

	for _, tc := range tests {
		err := verifyInput(tc.input, tc.banner)
		gotErr := err != nil

		if gotErr != tc.wantErr {
			t.Errorf("verifyInput(%q, %q) got error= %v, want error= %t", tc.input, tc.banner, err, tc.wantErr)
		}
	}
}

func TestGetCharLines(t *testing.T) {
	tests := []struct {
		char rune
		want []string
	}{
		{'!', []string{"ex1", "ex2", "ex3", "ex4", "ex5", "ex6", "ex7", "ex8"}},
		{' ', []string{"sp1", "sp2", "sp3", "sp4", "sp5", "sp6", "sp7", "sp8"}},
	}

	for _, tc := range tests {
		got := getCharLines(fakeLines, tc.char)
		if slices.Equal(got, tc.want) != true {
			t.Errorf("getCharLines(fakeLines, %q)= %v, want= %v", tc.char, got, tc.want)

		}
	}

}

func TestRenderLine(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"!", "ex1\nex2\nex3\nex4\nex5\nex6\nex7\nex8\n"},
		{" ", "sp1\nsp2\nsp3\nsp4\nsp5\nsp6\nsp7\nsp8\n"},
		{"  ", "sp1sp1\nsp2sp2\nsp3sp3\nsp4sp4\nsp5sp5\nsp6sp6\nsp7sp7\nsp8sp8\n"},
		{"! ", "ex1sp1\nex2sp2\nex3sp3\nex4sp4\nex5sp5\nex6sp6\nex7sp7\nex8sp8\n"},
		{"!!", "ex1ex1\nex2ex2\nex3ex3\nex4ex4\nex5ex5\nex6ex6\nex7ex7\nex8ex8\n"},
	}

	for _, tc := range tests {
		got := renderLine(fakeLines, tc.input)
		if got != tc.want {
			t.Errorf("renderLine(fakeLines, %q) = %q , want = %q", tc.input, got, tc.want)
		}
	}
}

func TestRender(t *testing.T) {
	exBlock := "ex1\nex2\nex3\nex4\nex5\nex6\nex7\nex8\n"
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"\\n", "\n"},
		{"!", exBlock},
		{"!\\n!", exBlock + exBlock},
		{"!\\n\\n!", exBlock + "\n" + exBlock},
		{"\\n!", "\n" + exBlock},
	}

	for _, tc := range tests {
		got := render(fakeLines, tc.input)
		if got != tc.want {
			t.Errorf("render(fakeLines, %q) = %q , want = %q", tc.input, got, tc.want)
		}
	}
}

func TestLoadBanner(t *testing.T) {
	tests := []struct {
		input    string
		lenLines int
		wantErr  bool
	}{
		{"standard.txt", 856, false},
		{"shadow.txt", 856, false},
		{"thinkertoy.txt", 856, false},
		{"banana.txt", 0, true},
		{"standard", 0, true},
	}

	for _, tc := range tests {
		got, err := loadBanner(tc.input)
		gotErr := err != nil

		if gotErr != tc.wantErr {
			t.Errorf("loadBanner(%q) got error= %v, want error= %t", tc.input, err, tc.wantErr)
		}
		if len(got) != tc.lenLines {
			t.Errorf("loadBanner(%q) got length= %d, want length= %d", tc.input, len(got), tc.lenLines)
		}

		for i, line := range got {
			if strings.Contains(line, "\r") {
				t.Errorf("loadBanner(%q): line %d has \\r", tc.input, i)
				break
			}	
		}
	}
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		input     string
		banner    string
		wantErr   bool
		wantLines int
	}{
		{"Hello", "standard", false, 8},
		{"Hello\\n\\nWorld", "shadow", false, 17},
		{"", "thinkertoy", false, 0},
		{"é", "standard", true, 0},
		{"Hello", "banana", true, 0},
	}

	for _, tc := range tests {
		got, err := Generate(tc.input, tc.banner)
		gotErr := err != nil

		if strings.Count(got, "\n") != tc.wantLines {
			t.Errorf("Generate(%q, %q): has %d line, wants %d lines", tc.input, tc.banner, strings.Count(got, "\n"), tc.wantLines)
		}

		if gotErr != tc.wantErr {
			t.Errorf("Generate(%q,%q): got error= %v, want error= %t", tc.input, tc.banner, err, tc.wantErr)
		}

	}
}
