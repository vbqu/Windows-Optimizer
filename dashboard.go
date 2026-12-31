package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

//go:embed dashboard.html
var page []byte

type request struct {
	Action      string
	Game        gameOptions
	Effects     []bool
	Extra       []bool
	Plan, Floor int
	Target      int
}
type result map[string]any
type session struct {
	mu          sync.Mutex
	host, token string
	last        time.Time
	done        bool
	handle      func(request) (result, error)
}

func (s *session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Host != s.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.URL.Path != "/local" || r.Header.Get("Origin") != "http://"+s.host || r.Header.Get("X-Session") != s.token {
		http.Error(w, "Forbidden", 403)
		return
	}
	var q request
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Bad request", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		http.Error(w, "Closed", 410)
		return
	}
	var out result
	var err error
	if q.Action == "quit" {
		s.done = true
		out = result{"closed": true}
	} else {
		out, err = s.handle(q)
	}
	s.last = time.Now()
	if err != nil {
		out = result{"error": err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
func serveDashboard(run func(request) (result, error), launch func(string) bool) bool {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return false
	}
	defer l.Close()
	s := &session{host: l.Addr().String(), token: rand.Text(), last: time.Now(), handle: run}
	server := http.Server{Handler: s, ReadTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
	if !launch("http://" + s.host + "/#" + s.token) {
		return false
	}
	stop := make(chan struct{})
	go func() { server.Serve(l); close(stop) }()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return false
		case <-t.C:
			s.mu.Lock()
			end := s.done || time.Since(s.last) > 90*time.Second
			if end {
				s.done = true
			}
			s.mu.Unlock()
			if end {
				server.Shutdown(context.Background())
				return true
			}
		}
	}
}

var floors = []uint32{5, 10, 25, 50, 75, 100}

func selected(q request, values [settingCount]value, ok [settingCount]bool) ([]change, error) {
	if len(q.Extra) != 0 && len(q.Extra) != len(extras) {
		return nil, fmt.Errorf("Invalid pointer and menu choices")
	}
	if len(q.Effects) != power || q.Plan < 0 || q.Plan > len(plans) || q.Floor < 0 || q.Floor > len(floors) || q.Plan*q.Floor != 0 {
		return nil, fmt.Errorf("Choose a plan or CPU minimum separately")
	}
	var cs []change
	for i, v := range values {
		if !ok[i] {
			continue
		}
		next := v
		switch i {
		case power:
			if q.Plan > 0 {
				next.Scheme = plans[q.Plan-1]
			}
		case minimum:
			if q.Floor > 0 {
				next.Percent = floors[q.Floor-1]
			}
		default:
			if i < power {
				next.On = q.Effects[i]
			} else if len(q.Extra) > 0 {
				next.On = q.Extra[i-extraStart]
			}
		}
		if v != next {
			cs = append(cs, change{i, v, next})
		}
	}
	return cs, validate(cs)
}
