package system

import (
	"os"
	"testing"
)

func TestParseStatusUIDUsesEffectiveUID(t *testing.T) {
	status := "Name:\tsleep\nUmask:\t0022\nState:\tS (sleeping)\nUid:\t1000\t0\t0\t0\nGid:\t1000\t1000\t1000\t1000\n"
	uid, err := parseStatusUID(status)
	if err != nil {
		t.Fatalf("parseStatusUID returned error: %v", err)
	}
	if uid != 0 {
		t.Errorf("parseStatusUID = %d, want the effective UID 0", uid)
	}
}

func TestParseStatusUIDErrors(t *testing.T) {
	for name, status := range map[string]string{
		"missing":   "Name:\tsleep\nGid:\t0\t0\t0\t0\n",
		"truncated": "Uid:\t1000\n",
		"garbage":   "Uid:\t1000\tabc\t0\t0\n",
	} {
		if _, err := parseStatusUID(status); err == nil {
			t.Errorf("%s: parseStatusUID returned no error", name)
		}
	}
}

func TestProcessUIDOfSelf(t *testing.T) {
	uid, err := processUID(os.Getpid())
	if err != nil {
		t.Fatalf("processUID returned error: %v", err)
	}
	if uid != os.Geteuid() {
		t.Errorf("processUID = %d, want %d", uid, os.Geteuid())
	}
}
