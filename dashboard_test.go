package main

import (
	"fmt"
	"os"
	"testing"
)

func TestSelectDashboard(t *testing.T) {
	var state [minimum + 1]value
	var ok [minimum + 1]bool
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
			return result{"effects": []bool{true, true, true, true, true, true, true}, "ok": []bool{true, true, true, true, true, true, true, true, true}, "plan": "Balanced", "floor": "5%", "cpuName": "Test processor"}, nil
		case "metrics":
			return result{"cpu": 12, "ram": 42, "text": "Windows drive   80 GiB free"}, nil
		case "install", "ping":
			return result{}, nil
		case "apply":
			if len(q.Effects) == 7 && !q.Effects[0] && q.Effects[5] {
				return nil, fmt.Errorf("Fixture received Gaming")
			}
		}
		return nil, fmt.Errorf("Unexpected request")
	}, func(url string) bool { fmt.Println(url); return true })
}
