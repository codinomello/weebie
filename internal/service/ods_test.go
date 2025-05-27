package service

import (
	"errors"
	"testing"
)

func TestODSService(t *testing.T) {
	svc := NewODSService()
	if got := len(svc.GetAllODS()); got != 17 {
		t.Fatalf("count = %d, want 17", got)
	}
	goal, err := svc.GetODSByNumber(1)
	if err != nil || goal.Number != 1 {
		t.Fatalf("goal = %v, error = %v", goal, err)
	}
	if _, err := svc.GetODSByNumber(0); !errors.Is(err, ErrODSNotFound) {
		t.Fatalf("unexpected error: %v", err)
	}
}
