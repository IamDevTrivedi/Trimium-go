package user

import "testing"

func TestNewRepository(t *testing.T) {
	if repo := NewRepository(nil, nil, nil); repo == nil {
		t.Fatal("expected NewRepository to return a non-nil repository")
	}
}
