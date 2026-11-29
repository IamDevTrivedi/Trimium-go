package root

import "testing"

func TestNewService(t *testing.T) {
	if svc := NewService(nil, nil); svc == nil {
		t.Fatal("expected NewService to return a non-nil service")
	}
}

func TestService_GetAppInfo(t *testing.T) {
	svc := NewService(nil, nil)

	info, err := svc.GetAppInfo(t.Context())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if info == nil {
		t.Fatal("expected app info, got nil")
	}
	if info.Name != "Trimium API" {
		t.Errorf("expected name %q, got %q", "Trimium API", info.Name)
	}
	if info.Version != "1.0.0" {
		t.Errorf("expected version %q, got %q", "1.0.0", info.Version)
	}
	if info.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", info.Status)
	}
}
