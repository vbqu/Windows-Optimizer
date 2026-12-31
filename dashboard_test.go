package main

import (
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestSelectDashboard(t *testing.T) {
	var state [settingCount]value
	var ok [settingCount]bool
	for i := range ok {
		ok[i] = true
	}
	state[power].Scheme = plans[0]
	state[minimum].Scheme = plans[0]
	req := request{Effects: make([]bool, power), Plan: 2}
	cs, e := selected(req, state, ok)
	if e != nil || len(cs) != 1 || cs[0].After.Scheme != plans[1] {
		t.Fatal(cs, e)
	}
	req.Floor = 2
	if _, e = selected(req, state, ok); e == nil {
		t.Fatal("mixed plan and minimum")
	}
	req.Plan = 0
	cs, e = selected(req, state, ok)
	if e != nil || cs[0].After.Percent != 10 {
		t.Fatal(cs, e)
	}
	ok[minimum] = false
	if _, e = selected(req, state, ok); e == nil {
		t.Fatal("unavailable minimum")
	}
}

// Optional integration fixture. All responses are in memory, including setup.
func TestBrowserFixture(t *testing.T) {
	mode := os.Getenv("OPTIMIZER_FIXTURE")
	if mode == "" {
		t.Skip("manual browser fixture")
	}
	serveDashboard(func(q request) (result, error) {
		switch q.Action {
		case "init":
			if mode == "setup" {
				return result{"setup": true, "path": "Example folder"}, nil
			}
			return result{"effects": []bool{true, true, true, true, true, true, true}, "ok": []bool{true, true, true, true, true, true, true, true, true, true, true, true, true, true}, "extra": []bool{true, false, true, true, false}, "plan": "Balanced", "floor": "5%", "cpuName": "Test processor"}, nil
		case "metrics":
			return result{"cpu": 12, "ram": 42, "text": "Windows drive   80 GiB free"}, nil
		case "install", "ping":
			return result{}, nil
		case "apply":
			if slices.Equal(q.Extra, []bool{false, true, true, true, false}) && slices.Equal(q.Effects, []bool{true, false, true, true, true, false, true}) && q.Plan == 2 && q.Floor == 0 {
				return result{"effects": q.Effects, "ok": []bool{true, true, true, true, true, true, true, true, true, true, true, true, true, true}, "extra": q.Extra, "plan": "High performance", "floor": "5%", "cpuName": "Test processor"}, nil
			}
			if slices.Equal(q.Effects, []bool{false, false, false, false, false, true, true}) && q.Plan == 0 && q.Floor == 0 {
				return nil, fmt.Errorf("Fixture received Gaming")
			}
		}
		return nil, fmt.Errorf("Unexpected request")
	}, func(url string) bool { fmt.Println(url); return true })
}

func TestExtraSettingsRoundTrip(t *testing.T) {
	var state [settingCount]value
	var ok [settingCount]bool
	req := request{Effects: make([]bool, power), Extra: make([]bool, len(extras))}
	for i := range extras {
		ok[extraStart+i] = true
		req.Extra[i] = true
	}
	cs, err := selected(req, state, ok)
	if err != nil || len(cs) != len(extras) {
		t.Fatal(cs, err)
	}
	m := fixture()
	if err = apply(m, cs); err != nil {
		t.Fatal(err)
	}
	undo, err := reverse(m, cs)
	if err != nil || len(undo) != len(extras) || apply(m, undo) != nil {
		t.Fatal(undo, err)
	}
	for i := range extras {
		if m.state[extraStart+i].On {
			t.Fatal(i)
		}
	}
	if power != 7 || minimum != 8 {
		t.Fatal("old backup keys changed")
	}
}
