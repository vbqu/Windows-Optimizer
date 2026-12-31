package main

import (
	"errors"
	"testing"
	"time"
)

func TestColorLimits(t *testing.T) {
	m, err := (gameOptions{Saturation: 100, Contrast: 100}).colors()
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range m {
		if i%6 == 0 && v != 1 || i%6 != 0 && v != 0 {
			t.Fatal(m)
		}
	}
	if _, err := (gameOptions{Saturation: 161, Contrast: 100}).colors(); err == nil {
		t.Fatal("range")
	}
}
func TestPreviewExpiry(t *testing.T) {
	now := time.Now()
	s := gameSession{deadline: now, revert: func() error { return errors.New("busy") }}
	if s.keep(now) == nil || s.restore() == nil || s.revert == nil {
		t.Fatal("expired or lost rollback")
	}
	calls := 0
	s.revert = func() error { calls++; return nil }
	if s.keep(now.Add(-time.Second)) != nil || !s.deadline.IsZero() {
		t.Fatal("keep")
	}
	s.restore()
	s.restore()
	if calls != 1 {
		t.Fatal(calls)
	}
}
