package sender_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gokrazy/rsync/internal/rsynctest"
)

// TestSenderDeleteRemoteShell pushes with --delete to tridge rsync, which
// (protocol >= 29) expects the filter list before the file list.
func TestSenderDeleteRemoteShell(t *testing.T) {
	t.Parallel()

	rsh := tridgeRemoteShell(t, "the receiver must be tridge rsync")
	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest := filepath.Join(tmp, "dest")
	writeTestFile(t, filepath.Join(source, "hello"), "world")
	writeTestFile(t, filepath.Join(dest, "stale"), "must be deleted")
	writeTestFile(t, filepath.Join(dest, "keep"), "excluded, must survive --delete")

	rsynctest.Run(t, "gokr-rsync",
		"-rt",
		"--delete",
		"--exclude=keep",
		"-e", rsh,
		source+"/",
		"localhost:"+dest+"/")

	if got, err := os.ReadFile(filepath.Join(dest, "hello")); err != nil || string(got) != "world" {
		t.Errorf("dest/hello: got %q, %v; want %q", got, err, "world")
	}
	if _, err := os.Stat(filepath.Join(dest, "stale")); !os.IsNotExist(err) {
		t.Errorf("dest/stale was not deleted (stat: %v)", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "keep")); err != nil {
		t.Errorf("dest/keep was deleted although excluded: %v", err)
	}
}
