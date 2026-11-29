package receiver

import (
	"io/fs"
	"os"

	"github.com/gokrazy/rsync/internal/log"
	"github.com/gokrazy/rsync/internal/progress"
	"github.com/gokrazy/rsync/internal/rsyncopts"
	"github.com/gokrazy/rsync/internal/rsyncos"
	"github.com/gokrazy/rsync/internal/rsyncwire"
)

// TransferOpts is a subset of Opts which is required for implementing a receiver.
type TransferOpts struct {
	Verbose  bool
	DryRun   bool
	Server   bool
	Progress bool

	DeleteMode        bool
	PreserveGid       bool
	PreserveUid       bool
	PreserveLinks     bool
	PreservePerms     bool
	PreserveDevices   bool
	PreserveSpecials  bool
	PreserveTimes     bool
	PreserveHardlinks bool
	IgnoreTimes       bool
	AlwaysChecksum    bool
	DoFsync           bool
	KeepPartial       bool
	SparseFiles       bool

	InfoGTE  func(rsyncopts.InfoLevel, uint16) bool
	DebugGTE func(rsyncopts.DebugLevel, uint16) bool
}

// A LinkDest is an additional directory on the receiver in which to look for
// files identical to the sender's (--link-dest). Matching files are
// hard-linked into the destination instead of being transferred.
type LinkDest struct {
	// Path is the absolute path of the directory.
	Path string
	// Root is an open handle for the directory at Path.
	Root *os.Root
}

type Transfer struct {
	// config
	Logger    log.Logger
	Opts      *TransferOpts
	Dest      string
	DestRoot  *os.Root
	LinkDests []LinkDest
	Env       *rsyncos.Env
	Progress  progress.Printer

	// state
	Conn         *rsyncwire.Conn
	Seed         int32
	IOErrors     int32
	Users        map[int32]mapping
	Groups       map[int32]mapping
	defaultPerms fs.FileMode
	retouchDirs  []retouchDir
}

type retouchDir struct {
	f    *File
	perm fs.FileMode
}

func (rt *Transfer) listOnly() bool { return rt.Dest == "" }
