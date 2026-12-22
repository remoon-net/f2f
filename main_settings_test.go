package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"

	"remoon.net/we/internal/userprefs"
)

func TestPocketBaseDataDirUsesUserData(t *testing.T) {
	userData := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, userData)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	dir, err := pocketBaseDataDir()
	if err != nil {
		t.Fatalf("pocketBaseDataDir: %v", err)
	}
	if want := filepath.Join(userData, "pb_data"); dir != want {
		t.Fatalf("pocketBaseDataDir = %q, want %q", dir, want)
	}
}

func TestAppSettingsSetPortAppliesAndPersists(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	var applied []int
	s := &appSettings{
		port: userprefs.DefaultPort,
		apply: func(port int) error {
			applied = append(applied, port)
			return nil
		},
	}
	if err := s.SetPort(18080); err != nil {
		t.Fatalf("SetPort: %v", err)
	}
	if s.Port() != 18080 || userprefs.Port() != 18080 {
		t.Fatalf("port = %d, prefs = %d, want 18080", s.Port(), userprefs.Port())
	}
	if len(applied) != 1 || applied[0] != 18080 {
		t.Fatalf("applied = %v, want [18080]", applied)
	}
	if err := s.SetPort(18080); err != nil {
		t.Fatalf("SetPort same port: %v", err)
	}
	if len(applied) != 2 || applied[1] != 18080 {
		t.Fatalf("same port should re-apply; applied = %v", applied)
	}

	bindErr := errors.New("bind failed")
	s.apply = func(int) error { return bindErr }
	if err := s.SetPort(18081); !errors.Is(err, bindErr) {
		t.Fatalf("SetPort error = %v, want %v", err, bindErr)
	}
	if s.Port() != 18080 || userprefs.Port() != 18080 {
		t.Fatalf("failed SetPort changed port to %d / prefs %d", s.Port(), userprefs.Port())
	}
}
