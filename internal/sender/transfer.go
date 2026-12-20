package sender

import (
	"fmt"
	"io"

	"github.com/gokrazy/rsync/internal/log"
	"github.com/gokrazy/rsync/internal/progress"
	"github.com/gokrazy/rsync/internal/rsyncopts"
	"github.com/gokrazy/rsync/internal/rsyncos"
	"github.com/gokrazy/rsync/internal/rsyncwire"
)

type Osenv struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// TransferOpts is a subset of Opts which is required for implementing a receiver.
type TransferOpts struct {
	Verbose bool
	DryRun  bool

	DeleteMode        bool
	PreserveGid       bool
	PreserveUid       bool
	PreserveLinks     bool
	PreservePerms     bool
	PreserveDevices   bool
	PreserveSpecials  bool
	PreserveTimes     bool
	PreserveHardlinks bool
}

type Transfer struct {
	// config
	// Opts *Opts
	Logger   log.Logger
	Opts     *rsyncopts.Options
	Env      *rsyncos.Env
	Progress progress.Printer
	Source   FileSource // for modules specifying a fs.FS

	// state
	Conn      *rsyncwire.Conn
	Seed      int32
	lastMatch int64

	// IOErrors holds the files that could not be read (while walking or
	// sending), at most MaxIOErrors messages; IOErrorsTotal counts all of
	// them. tridge rsync counts them in io_error and exits with RERR_PARTIAL
	// (23); the client returns them in a *rsync.PartialTransferError.
	IOErrors      []string
	IOErrorsTotal int
}

// MaxIOErrors is the number of I/O error messages kept in Transfer.IOErrors.
const MaxIOErrors = 100

func (st *Transfer) ioErr(format string, v ...any) {
	msg := fmt.Sprintf(format, v...)
	st.Logger.Printf("%s", msg)
	st.IOErrorsTotal++
	if len(st.IOErrors) < MaxIOErrors {
		st.IOErrors = append(st.IOErrors, msg)
	}
}

//func (rt *Transfer) listOnly() bool { return rt.Dest == "" }
