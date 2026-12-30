package main

import "fmt"

type reading struct{ cpu, ram float64 }
type comparison struct {
	baseline *reading
	samples  []reading
	running  bool
}

func (c *comparison) start() { c.samples = nil; c.running = true }
func (c *comparison) record(v reading) string {
	if !c.running {
		return ""
	}
	if v.cpu < 0 || v.cpu > 100 || v.ram < 0 || v.ram > 100 {
		c.running = false
		return "Counters unavailable. Try again."
	}
	c.samples = append(c.samples, v)
	if len(c.samples) < 5 {
		return fmt.Sprintf("Sampling %d/5   ·   Keep the workload steady.", len(c.samples))
	}
	c.running = false
	var avg reading
	for _, s := range c.samples {
		avg.cpu += s.cpu / 5
		avg.ram += s.ram / 5
	}
	if c.baseline == nil {
		c.baseline = &avg
		return fmt.Sprintf("Baseline    CPU %.1f%%     RAM %.1f%%     ·     Repeat after your changes.", avg.cpu, avg.ram)
	}
	return fmt.Sprintf("CPU  %.1f%% → %.1f%%    /    RAM  %.1f%% → %.1f%%    ·    Five readings per run", c.baseline.cpu, avg.cpu, c.baseline.ram, avg.ram)
}
