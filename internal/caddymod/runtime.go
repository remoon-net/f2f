package caddymod

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

type Profile struct {
	Title  string `json:"title"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type HomeInfo struct {
	Name     string
	Profile  Profile
	Services []ServiceInfo
}

type discoveryResponse struct {
	V        int           `json:"v"`
	Name     string        `json:"name"`
	Profile  Profile       `json:"profile"`
	Services []ServiceInfo `json:"services"`
}

func (i HomeInfo) discovery() discoveryResponse {
	services := i.Services
	if services == nil {
		services = []ServiceInfo{}
	}
	return discoveryResponse{
		V:        1,
		Name:     i.Name,
		Profile:  i.Profile,
		Services: services,
	}
}

// HomeInfoProvider loads homepage/discovery data on demand so changes to the
// store are reflected immediately.
type HomeInfoProvider func() (HomeInfo, error)

// Runtime holds in-process dependencies injected into the custom Caddy handlers.
type Runtime struct {
	PB     http.Handler
	Web    http.Handler
	Home   http.Handler
	Tunnel http.Handler
	Info   HomeInfoProvider
}

var current atomic.Pointer[Runtime]

func SetRuntime(rt *Runtime) {
	current.Store(rt)
}

func getRuntime() *Runtime {
	return current.Load()
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
