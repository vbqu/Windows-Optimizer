package main

import (
	"fmt"
	"time"
)

type gameOptions struct {
	Mode                             string
	Saturation, Contrast, Brightness int
}
type matrix [25]float32

func (o gameOptions) colors() (matrix, error) {
	var m matrix
	if o.Saturation < 50 || o.Saturation > 160 || o.Contrast < 80 || o.Contrast > 125 || o.Brightness < -12 || o.Brightness > 12 {
		return m, fmt.Errorf("Color values outside preview limits")
	}
	s, c := float32(o.Saturation)/100, float32(o.Contrast)/100
	for i, w := range []float32{.2126, .7152, .0722} {
		for j := 0; j < 3; j++ {
			m[i*5+j] = w * (1 - s) * c
		}
		m[i*5+i] += s * c
		m[20+i] = (1-c)/2 + float32(o.Brightness)/100
	}
	m[18], m[24] = 1, 1
	return m, nil
}

// The preview runs independently of the browser. Closing the page cannot
// acknowledge a mode change, and the timer still fires if the UI freezes.
type gameSession struct {
	revert   func() error
	deadline time.Time
}

func (s *gameSession) restore() error {
	if s.revert != nil {
		if err := s.revert(); err != nil {
			return err
		}
	}
	*s = gameSession{}
	return nil
}
func (s *gameSession) keep(now time.Time) error {
	if s.deadline.IsZero() || !now.Before(s.deadline) {
		return fmt.Errorf("Preview expired")
	}
	s.deadline = time.Time{}
	return nil
}
