package receiver_test

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gokrazy/rsync"
	"github.com/gokrazy/rsync/internal/rsyncopts"
	"github.com/gokrazy/rsync/internal/rsyncostest"
	"github.com/gokrazy/rsync/internal/rsynctest"
	"github.com/gokrazy/rsync/internal/testlogger"
	"github.com/gokrazy/rsync/rsyncclient"
	"github.com/gokrazy/rsync/rsyncd"
)

var linkDestBaseTime = time.Unix(1700000000, 0)

func writeLinkDestFile(t *testing.T, fn, content string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(fn), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fn, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(fn, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// writeLinkDestSource creates a source tree with one file per case of
// interest: a file that remains unchanged between syncs, an unchanged file
// in a subdirectory, a file whose content changes and a file whose mtime
// changes (without a content change).
func writeLinkDestSource(t *testing.T, source string) {
	t.Helper()
	writeLinkDestFile(t, filepath.Join(source, "unchanged"), "unchanged content", linkDestBaseTime)
	writeLinkDestFile(t, filepath.Join(source, "subdir", "nested"), "nested content", linkDestBaseTime)
	writeLinkDestFile(t, filepath.Join(source, "changed"), "old content", linkDestBaseTime)
	writeLinkDestFile(t, filepath.Join(source, "touched"), "touched content", linkDestBaseTime)
}

func modifyLinkDestSource(t *testing.T, source string) {
	t.Helper()
	writeLinkDestFile(t, filepath.Join(source, "changed"), "new content", linkDestBaseTime.Add(time.Hour))
	// Change only the mtime of the touched file, not its content.
	touched := filepath.Join(source, "touched")
	mtime := linkDestBaseTime.Add(time.Hour)
	if err := os.Chtimes(touched, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func mustSameFile(t *testing.T, a, b string) bool {
	t.Helper()
	sta, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	stb, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(sta, stb)
}

// verifyLinkDest checks that a sync into dest2 with --link-dest=dest1
// hard-linked the unchanged files, transferred the others and left dest1
// untouched.
func verifyLinkDest(t *testing.T, dest1, dest2 string) {
	t.Helper()

	// Unchanged files share the inode with the link-dest directory:
	if !mustSameFile(t, filepath.Join(dest1, "unchanged"), filepath.Join(dest2, "unchanged")) {
		t.Errorf("unchanged: expected a hard link between dest1 and dest2")
	}
	if !mustSameFile(t, filepath.Join(dest1, "subdir", "nested"), filepath.Join(dest2, "subdir", "nested")) {
		t.Errorf("subdir/nested: expected a hard link between dest1 and dest2")
	}

	// Changed files do not:
	if mustSameFile(t, filepath.Join(dest1, "changed"), filepath.Join(dest2, "changed")) {
		t.Errorf("changed: unexpectedly hard-linked between dest1 and dest2")
	}
	if mustSameFile(t, filepath.Join(dest1, "touched"), filepath.Join(dest2, "touched")) {
		t.Errorf("touched: unexpectedly hard-linked between dest1 and dest2")
	}

	// dest2 received the new content:
	got, err := os.ReadFile(filepath.Join(dest2, "changed"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "new content"; string(got) != want {
		t.Errorf("dest2/changed: got %q, want %q", got, want)
	}

	// dest1 remains untouched:
	got, err = os.ReadFile(filepath.Join(dest1, "changed"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "old content"; string(got) != want {
		t.Errorf("dest1/changed: got %q, want %q", got, want)
	}
	st, err := os.Stat(filepath.Join(dest1, "touched"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := st.ModTime().Truncate(time.Second), linkDestBaseTime; !got.Equal(want) {
		t.Errorf("dest1/touched: mtime changed to %v, want %v", got, want)
	}
}

func TestLinkDest(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest1 := filepath.Join(tmp, "dest1")
	dest2 := filepath.Join(tmp, "dest2")

	writeLinkDestSource(t, source)

	// start a server to sync from
	srv := rsynctest.New(t, rsynctest.InteropModule(source))

	// first sync into dest1
	rsynctest.Run(t, "gokr-rsync",
		"-a",
		"rsync://localhost:"+srv.Port+"/interop/",
		dest1)

	modifyLinkDestSource(t, source)

	// second sync into dest2, hard-linking unchanged files to dest1
	rsynctest.Run(t, "gokr-rsync",
		"-a",
		"--link-dest="+dest1,
		"rsync://localhost:"+srv.Port+"/interop/",
		dest2)

	verifyLinkDest(t, dest1, dest2)
}

func TestLinkDestRelative(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest1 := filepath.Join(tmp, "dest1")
	dest2 := filepath.Join(tmp, "dest2")

	writeLinkDestSource(t, source)

	srv := rsynctest.New(t, rsynctest.InteropModule(source))

	rsynctest.Run(t, "gokr-rsync",
		"-a",
		"rsync://localhost:"+srv.Port+"/interop/",
		dest1)

	modifyLinkDestSource(t, source)

	// A relative --link-dest path is relative to the destination directory.
	rsynctest.Run(t, "gokr-rsync",
		"-a",
		"--link-dest=../dest1",
		"rsync://localhost:"+srv.Port+"/interop/",
		dest2)

	verifyLinkDest(t, dest1, dest2)
}

// TestLinkDestServerReceiver exercises --link-dest on the receiving server
// (rsync --server over a pipe, like a push over SSH): the client forwards the
// option to the server, which hard-links unchanged files.
func TestLinkDestServerReceiver(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	dest1 := filepath.Join(tmp, "dest1")
	dest2 := filepath.Join(tmp, "dest2")

	writeLinkDestSource(t, source)

	push := func(dest string, extraArgs ...string) {
		args := append([]string{"-a"}, extraArgs...)
		client, err := rsyncclient.New(args,
			rsyncclient.WithSender(),
			rsyncclient.WithStderr(testlogger.New(t)),
			rsyncclient.DontRestrict())
		if err != nil {
			t.Fatal(err)
		}

		srv, err := rsyncd.NewServer(nil,
			rsyncd.WithStderr(testlogger.New(t)),
			rsyncd.DontRestrict())
		if err != nil {
			t.Fatal(err)
		}

		// stdin from the view of the rsync server
		stdinrd, stdinwr := io.Pipe()
		stdoutrd, stdoutwr := io.Pipe()
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn := rsyncd.NewConnection(stdinrd, stdoutwr, "<io.Pipe>")
			osenv := rsyncostest.New(t)
			pc := rsyncopts.NewContext(rsyncopts.NewOptions(osenv))
			if err := pc.ParseArguments(osenv, client.ServerCommandOptions(dest)); err != nil {
				t.Errorf("parsing server args: %v", err)
				return
			}
			if err := srv.InternalHandleConn(ctx, conn, nil, pc); err != nil {
				t.Error(err)
			}
		}()

		rw := &rsync.BothCloser{
			ReadCloser:  stdoutrd,
			WriteCloser: stdinwr,
		}
		if _, err := client.Run(ctx, rw, []string{source + "/"}); err != nil {
			t.Fatal(err)
		}
		wg.Wait()
	}

	push(dest1)

	modifyLinkDestSource(t, source)

	push(dest2, "--link-dest="+dest1)

	verifyLinkDest(t, dest1, dest2)
}
