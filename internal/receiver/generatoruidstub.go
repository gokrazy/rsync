//go:build !linux && !darwin

package receiver

import "io/fs"

func (rt *Transfer) setUid(_ *File, st fs.FileInfo) (fs.FileInfo, error) {
	return st, nil
}

func unchangedUidGid(_ *TransferOpts, _ *File, _ fs.FileInfo) bool {
	return true
}
