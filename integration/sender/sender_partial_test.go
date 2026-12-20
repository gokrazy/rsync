package sender_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gokrazy/rsync"
	"github.com/gokrazy/rsync/internal/testlogger"
	"github.com/gokrazy/rsync/rsynccmd"
)

func skipIfPermissionsNotEnforced(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not enforced on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("permission bits are not enforced for root")
	}
}

// runPartial runs gokr-rsync and expects a partial transfer: an
// *rsync.PartialTransferError mentioning want, together with valid stats.
func runPartial(t *testing.T, want string, args ...string) {
	t.Helper()
	cmd := rsynccmd.Command(args[0], args[1:]...)
	cmd.Stdout = testlogger.New(t)
	cmd.Stderr = testlogger.New(t)
	cmd.DontRestrict = true
	res, err := cmd.Run(t.Context())
	var pe *rsync.PartialTransferError
	if !errors.As(err, &pe) {
		t.Fatalf("got error %v, want *rsync.PartialTransferError", err)
	}
	if pe.Total < 1 || len(pe.Errors) < 1 {
		t.Errorf("PartialTransferError has Total=%d, %d messages; want at least 1", pe.Total, len(pe.Errors))
	}
	if !strings.Contains(pe.Error(), want) {
		t.Errorf("PartialTransferError %q does not mention %q", pe.Error(), want)
	}
	if res == nil || res.Stats == nil {
		t.Errorf("no transfer stats returned with the PartialTransferError")
	}
}

// TestSenderPartialUnreadable: a source file that cannot be read is skipped,
// the rest of the transfer completes and the error is reported.
func TestSenderPartialUnreadable(t *testing.T) {
	t.Parallel()
	skipIfPermissionsNotEnforced(t)

	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest := filepath.Join(tmp, "dest")
	writeTestFile(t, filepath.Join(source, "hello"), "world")
	secret := filepath.Join(source, "secret")
	writeTestFile(t, secret, "unreadable")
	if err := os.Chmod(secret, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}

	rsh := tridgeRemoteShell(t, "the receiver must be tridge rsync")
	runPartial(t, "secret", "gokr-rsync", "-rt", "-e", rsh, source+"/", "localhost:"+dest+"/")

	if got, err := os.ReadFile(filepath.Join(dest, "hello")); err != nil || string(got) != "world" {
		t.Errorf("dest/hello: got %q, %v; want %q", got, err, "world")
	}
}

// TestSenderPartialReceiverError: the receiver cannot replace a non-empty
// directory with a file (no --force, no --delete) and reports it with
// MsgError; the transfer continues instead of aborting.
func TestSenderPartialReceiverError(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest := filepath.Join(tmp, "dest")
	writeTestFile(t, filepath.Join(source, "hello"), "world")
	writeTestFile(t, filepath.Join(source, "clash"), "a file")
	writeTestFile(t, filepath.Join(dest, "clash", "sub"), "a non-empty directory")

	rsh := tridgeRemoteShell(t, "the receiver must be tridge rsync")
	runPartial(t, "clash", "gokr-rsync", "-rt", "-e", rsh, source+"/", "localhost:"+dest+"/")

	if got, err := os.ReadFile(filepath.Join(dest, "hello")); err != nil || string(got) != "world" {
		t.Errorf("dest/hello: got %q, %v; want %q", got, err, "world")
	}
}
