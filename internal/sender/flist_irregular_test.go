package sender

import (
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/gokrazy/rsync/internal/log"
	"github.com/gokrazy/rsync/internal/rsyncopts"
	"github.com/gokrazy/rsync/internal/rsyncos"
	"github.com/gokrazy/rsync/internal/rsyncwire"
	"github.com/google/go-cmp/cmp"
)

// mapSource is a FileSource backed by an in-memory file system.
type mapSource struct{ fstest.MapFS }

func (m mapSource) FS() fs.FS                       { return m.MapFS }
func (m mapSource) Open(string) (File, error)       { return nil, fs.ErrInvalid }
func (m mapSource) Readlink(string) (string, error) { return "", fs.ErrInvalid }
func (m mapSource) Close() error                    { return nil }

// TestWalkSkipsIrregular verifies that entries Go reports as
// fs.ModeIrregular (on Windows: junctions and other reparse points) are not
// put into the file list, while everything else still is.
func TestWalkSkipsIrregular(t *testing.T) {
	osenv := &rsyncos.Env{Stdout: nopClose(io.Discard), Stderr: nopClose(io.Discard)}
	pc := rsyncopts.NewContext(rsyncopts.NewOptionsWithGokrazyDefaults(osenv))
	if err := pc.ParseArguments(osenv, []string{"--server", "--sender", "-r", ".", "."}); err != nil {
		t.Fatal(err)
	}
	st := &Transfer{
		Logger: log.New(io.Discard),
		Opts:   pc.Options,
		Env:    osenv,
		Conn:   &rsyncwire.Conn{Writer: nopClose(io.Discard)},
	}
	var fl fileList
	sw := &scopedWalker{
		st:       st,
		ioError:  func(err error) { t.Errorf("unexpected I/O error: %v", err) },
		conn:     st.Conn,
		fec:      &rsyncwire.Buffer{},
		excl:     &filterRuleList{},
		uidMap:   make(map[int32]string),
		gidMap:   make(map[int32]string),
		fileList: &fl,
		source: mapSource{fstest.MapFS{
			"hello":      {Data: []byte("world"), Mode: 0644},
			"junction":   {Mode: fs.ModeIrregular},
			"dir/inside": {Data: []byte("x"), Mode: 0644},
		}},
		requested: ".",
		subdir:    ".",
	}
	if err := sw.walk(); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range fl.Files {
		got = append(got, f.path)
	}
	want := []string{".", "dir", "dir/inside", "hello"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("file list: diff (-want +got):\n%s", diff)
	}
}
