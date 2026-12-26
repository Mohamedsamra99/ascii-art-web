package engine

import "testing"

func TestVerifyInputInvalidCharacter(t *testing.T) {
	err := verifyInput("é", "standard")

	if err == nil {
		t.Errorf("verifyInput(%q, %q) returned nil, want an error", "é", "standard")
	}
}

func TestVerifyInputValid(t *testing.T) {
	err := verifyInput("Hello", "shadow")

	if err != nil {
		t.Errorf("verifyInput(%q, %q) returned %v", "Hello", "shadow", err)
	}
}
