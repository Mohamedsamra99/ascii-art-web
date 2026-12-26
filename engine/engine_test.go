package engine

import "testing"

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
