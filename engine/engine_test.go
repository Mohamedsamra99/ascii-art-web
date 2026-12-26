package engine

import (
	"slices"
	"testing"
)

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
			t.Errorf("verifyInput(%q, %q) got error= %t, want error= %t", tc.input, tc.banner, gotErr, tc.wantErr)
		}
	}
}


func TestGetCharLines(t *testing.T) {
	fakeLines := []string{"", "sp1", "sp2", "sp3", "sp4", "sp5", "sp6", "sp7", "sp8", "", "ex1", "ex2", "ex3", "ex4", "ex5", "ex6", "ex7", "ex8"}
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
