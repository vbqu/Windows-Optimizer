package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mock struct {
	state          map[int]value
	reject, ignore int
	writes         int
}

func fixture() *mock {
	return &mock{map[int]value{0: {On: true}, 1: {On: true}, power: {Scheme: plans[0]}, minimum: {Scheme: plans[0], Percent: 100}}, -1, -1, 0}
}
func (m *mock) read(i int) (value, error) { return m.state[i], nil }
func (m *mock) write(i int, v value) error {
	m.writes++
	if i == m.reject {
		return os.ErrPermission
	}
	if i != m.ignore {
		m.state[i] = v
	}
	return nil
}

var sample = []change{{0, value{On: true}, value{}}, {1, value{On: true}, value{}}}

func TestRollback(t *testing.T) {
	for _, skip := range []bool{false, true} {
		m := fixture()
		if skip {
			m.ignore = 1
		} else {
			m.reject = 1
		}
		if apply(m, sample) == nil || !m.state[0].On || !m.state[1].On {
			t.Fatal(m)
		}
	}
}
func TestSnapshotUndo(t *testing.T) {
	m := fixture()
	d := t.TempDir()
	path, err := backup(d, sample)
	if err != nil {
		t.Fatal(err)
	}
	if err = apply(m, sample); err != nil {
		t.Fatal(err)
	}
	found, cs, err := latest(d)
	if err != nil || found != path {
		t.Fatal(err)
	}
	rev, e := reverse(m, cs)
	if e != nil || apply(m, rev) != nil || !m.state[0].On || !m.state[1].On {
		t.Fatal(e)
	}
	if remaining, e := reverse(m, cs); e != nil || len(remaining) > 0 {
		t.Fatal(e)
	}
}
func TestNoStaleWrites(t *testing.T) {
	m := fixture()
	m.state[0] = value{}
	if apply(m, sample) == nil || m.writes != 0 {
		t.Fatal(m)
	}
}
func TestPowerConflict(t *testing.T) {
	m := fixture()
	cs := []change{{power, m.state[power], value{Scheme: plans[1]}}}
	if apply(m, cs) != nil {
		t.Fatal("plan")
	}
	m.state[power] = value{Scheme: plans[2]}
	if _, e := reverse(m, cs); e == nil {
		t.Fatal("changed outside app")
	}
}
func TestCPU(t *testing.T) {
	m := fixture()
	cs := []change{{minimum, m.state[minimum], value{Scheme: plans[0], Percent: 5}}}
	if !strings.Contains(describe(cs), "100% → 5%") || apply(m, cs) != nil {
		t.Fatal("CPU")
	}
	undo, e := reverse(m, cs)
	if e != nil || apply(m, undo) != nil || m.state[minimum].Percent != 100 {
		t.Fatal(e)
	}
	cs[0].After.Percent = 101
	if validate(cs) == nil {
		t.Fatal("out of range")
	}
	cs[0].After = value{Scheme: plans[1], Percent: 5}
	if validate(cs) == nil {
		t.Fatal("different plan")
	}
}
func TestInvalidBackup(t *testing.T) {
	d := t.TempDir()
	if _, _, e := latest(d); e == nil {
		t.Fatal("empty")
	}
	if err := os.WriteFile(filepath.Join(d, "bad.json"), []byte("[{}]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, e := latest(d); e == nil {
		t.Fatal("invalid")
	}
	for _, cs := range [][]change{nil, {sample[0], sample[0]}, {{-1, value{}, value{On: true}}}, {{100, value{}, value{On: true}}}} {
		if validate(cs) == nil {
			t.Fatal(cs)
		}
	}
}

func TestComparison(t *testing.T) {
	c := comparison{}
	c.start()
	for i := 0; i < 5; i++ {
		c.record(reading{float64(i), 50})
	}
	if c.baseline == nil || c.baseline.cpu != 2 || c.running {
		t.Fatal(c)
	}
	c.start()
	var s string
	for i := 0; i < 5; i++ {
		s = c.record(reading{20, 55})
	}
	if !strings.Contains(s, "2.0% → 20.0%") || c.baseline.cpu != 2 {
		t.Fatal(s)
	}
	c.start()
	c.record(reading{-1, 60})
	if c.running {
		t.Fatal("missing counters")
	}
}
func TestInstall(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source")
	menu := filepath.Join(d, "Start")
	dest := filepath.Join(d, "Program")
	if err := os.WriteFile(src, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := install(src, dest, menu); err != nil {
		t.Fatal(err)
	}
	if b, e := os.ReadFile(filepath.Join(dest, "WindowsOptimizer.exe")); e != nil || string(b) != "fixture" {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(menu, "Windows Optimizer.cmd")); e != nil || !strings.Contains(string(b), "vbqu\\Windows Optimizer\\WindowsOptimizer.exe") {
		t.Fatal(string(b), e)
	}
}
