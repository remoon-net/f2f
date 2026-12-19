package userprefs

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestPortDefaultsAndPersists(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	if got := Port(); got != DefaultPort {
		t.Fatalf("default Port = %d, want %d", got, DefaultPort)
	}
	for _, port := range []int{0, -1, 65536} {
		if err := SetPort(port); err == nil {
			t.Errorf("SetPort(%d) should fail", port)
		}
	}
	if err := SetPort(18080); err != nil {
		t.Fatal(err)
	}
	if got := Port(); got != 18080 {
		t.Fatalf("Port = %d, want 18080", got)
	}

	if !AutoStart() {
		t.Fatal("AutoStart should default to true")
	}
	if err := SetAutoStart(false); err != nil {
		t.Fatal(err)
	}
	if AutoStart() {
		t.Fatal("AutoStart should be false after SetAutoStart(false)")
	}
	if err := SetAutoStart(true); err != nil {
		t.Fatal(err)
	}
	if !AutoStart() {
		t.Fatal("AutoStart should be true after SetAutoStart(true)")
	}
}
