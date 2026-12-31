package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTempInventory(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for _, n := range []string{"a", "b"} {
		if e := os.WriteFile(filepath.Join(dir, n), []byte("hello"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	old := now.Add(-8 * 24 * time.Hour)
	if e := os.Chtimes(filepath.Join(dir, "a"), old, old); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(dir, "nested"), 0700); e != nil {
		t.Fatal(e)
	}
	s, e := scanTemp(dir, now, 100)
	if e != nil || s.count != 2 || s.bytes != 10 || s.old != 1 || s.oldBytes != 5 || s.skipped != 1 || s.limited {
		t.Fatal(s, e)
	}
	s, e = scanTemp(dir, now, 1)
	if e != nil || !s.limited {
		t.Fatal(s, e)
	}
	if files, e := os.ReadDir(dir); e != nil || len(files) != 3 {
		t.Fatal(files, e)
	}
}
func TestDesktopProfile(t *testing.T) {
	p := desktopProfile{1, make([]bool, power)}
	p.Effects[1] = true
	b, _ := json.Marshal(p)
	if v, e := parseProfile(b); e != nil || !v.Effects[1] {
		t.Fatal(v, e)
	}
	for _, bad := range []string{"{}", `{"Version":1,"Effects":[true]}`, `{"Version":1,"Effects":[true,true,true,true,true,true,null]}`, `{"Version":2,"Effects":[true,true,true,true,true,true,true]}`} {
		if _, e := parseProfile([]byte(bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
