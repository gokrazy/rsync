package sender_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gokrazy/rsync/internal/rsynctest"
)

// tridgeRemoteShell writes a fake remote shell that runs tridge rsync
// locally instead of "ssh host rsync ...", so that tridge rsync is the
// remote side of the transfer.
func tridgeRemoteShell(t *testing.T, reason string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake remote shell needs a POSIX shell")
	}
	rsyncBin := rsynctest.TridgeOrGTFO(t, reason)
	rsh := filepath.Join(t.TempDir(), "rsh")
	// $1 is the host name, $2 the remote rsync program.
	script := "#!/bin/sh\nshift 2\nexec \"" + rsyncBin + "\" \"$@\"\n"
	if err := os.WriteFile(rsh, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	return rsh
}

func writeTestFile(t *testing.T, fn, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(fn), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fn, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
