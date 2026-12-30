package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args       []string
		wantText   string
		wantBanner string
		wantErr    bool
	}{
		{[]string{"prog", "Hello", "thinkertoy"}, "Hello", "thinkertoy", false},
		{[]string{"prog", "Hello"}, "Hello", "standard", false},
		{[]string{"prog"}, "", "", true},
		{[]string{"prog", "Hello", "shadow", "standard"}, "", "", true},
	}

	for _, tc := range tests {
		gotText, gotBanner, err := parseArgs(tc.args)
		gotErr := err != nil

		if gotErr != tc.wantErr {
			t.Errorf("parseArgs(%q) has error: %v, wants error: %t", tc.args, err, tc.wantErr)

		}

		if gotText != tc.wantText {
			t.Errorf("parseArgs(%q) has text: %q, wants text: %q", tc.args, gotText, tc.wantText)
		}

		if gotBanner != tc.wantBanner {
			t.Errorf("parseArgs(%q) has banner: %q, wants banner: %q", tc.args, gotBanner, tc.wantBanner)
		}
	}
}
