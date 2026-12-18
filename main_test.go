package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type recordingDoer struct {
	host string
	err  error
}

func (d *recordingDoer) Do(req *http.Request) (*http.Response, error) {
	d.host = req.URL.Host
	if d.err != nil {
		return nil, d.err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       http.NoBody,
	}, nil
}

func TestTunnelHandlerMapsFriendHome(t *testing.T) {
	doer := &recordingDoer{}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://alice.well.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if doer.host != "home.alice.well.localhost:7799" {
		t.Fatalf("forwarded host = %q", doer.host)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestTunnelHandlerKeepsServiceHost(t *testing.T) {
	doer := &recordingDoer{}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://blog.alice.well.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if doer.host != "blog.alice.well.localhost:7799" {
		t.Fatalf("forwarded host = %q", doer.host)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestTunnelHandlerReportsUnavailable(t *testing.T) {
	doer := &recordingDoer{err: errors.New("unknown friend")}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://blog.alice.well.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
}
