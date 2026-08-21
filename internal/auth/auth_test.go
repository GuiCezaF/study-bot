package auth

import "testing"

func TestIsOwner(t *testing.T) {
	if !IsOwner(123, 123) {
		t.Errorf("expected true for same ID")
	}
	if IsOwner(123, 456) {
		t.Errorf("expected false for different IDs")
	}
}
