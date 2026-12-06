//go:build linux || darwin

package receiver

import (
	"io/fs"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

var amRoot = os.Getuid() == 0

var inGroup = func() map[uint32]bool {
	m := make(map[uint32]bool)
	u, err := user.Current()
	if err != nil {
		return m
	}
	gids, err := u.GroupIds()
	if err != nil {
		return m
	}
	for _, gidString := range gids {
		gid64, err := strconv.ParseInt(gidString, 0, 64)
		if err != nil {
			return m
		}
		m[uint32(gid64)] = true
	}
	return m
}()

// unchangedUidGid reports whether the ownership of the file in st matches the
// sender's file f, as far as this process could adjust the ownership (like the
// ownership checks in rsync/generator.c:unchanged_attrs).
func unchangedUidGid(opts *TransferOpts, f *File, st fs.FileInfo) bool {
	stt := st.Sys().(*syscall.Stat_t)
	if opts.PreserveUid && amRoot && stt.Uid != uint32(f.Uid) {
		return false
	}
	if opts.PreserveGid && (amRoot || inGroup[uint32(f.Gid)]) && stt.Gid != uint32(f.Gid) {
		return false
	}
	return true
}

func (rt *Transfer) setUid(f *File, st fs.FileInfo) (fs.FileInfo, error) {
	stt := st.Sys().(*syscall.Stat_t)

	changeUid := rt.Opts.PreserveUid &&
		amRoot &&
		stt.Uid != uint32(f.Uid)

	changeGid := rt.Opts.PreserveGid &&
		(amRoot || inGroup[uint32(f.Gid)]) &&
		stt.Gid != uint32(f.Gid)

	if !changeUid && !changeGid {
		return st, nil
	}

	uid := stt.Uid
	if changeUid {
		uid = uint32(f.Uid)
	}
	gid := stt.Gid
	if changeGid {
		gid = uint32(f.Gid)
	}
	if err := rt.DestRoot.Lchown(f.Name, int(uid), int(gid)); err != nil {
		return nil, err
	}
	return rt.DestRoot.Lstat(f.Name)
}
