package main

import (
	"net"
	"strconv"
	"testing"
	"time"

	"remoon.net/well-net/internal/caddymod"
)

func TestLocalServiceStartStop(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))

	routes := caddymod.NewServiceRouter(caddyfile, func() ([]caddymod.ServiceRoute, error) {
		return nil, nil
	}, port)
	service := &localService{routes: routes}
	t.Cleanup(func() { _ = caddymod.Stop() })

	if err := service.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !service.Running() {
		t.Fatal("service should be running after Start")
	}
	if conn, err := net.DialTimeout("tcp", addr, time.Second); err != nil {
		t.Fatalf("listener not reachable after Start: %v", err)
	} else {
		_ = conn.Close()
	}

	if err := service.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if service.Running() {
		t.Fatal("service should be stopped after Stop")
	}
	deadline := time.Now().Add(time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			break
		}
		_ = conn.Close()
		if time.Now().After(deadline) {
			t.Fatalf("listener still open after Stop on %s", addr)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := service.Start(); err != nil {
		t.Fatalf("Start after Stop: %v", err)
	}
	if !service.Running() {
		t.Fatal("service should be running after restart")
	}
}
