//go:build linux || darwin

package receiver

import (
	"path/filepath"

	"golang.org/x/sys/unix"
)

// linkDestLink creates a hard link from name in the link-dest directory ld to
// name in the destination. Both parent directories are opened through the
// os.Root traversal-safe API and only the final path component is passed to
// linkat(2) (without following symlinks), so that neither path can be
// redirected through a concurrently inserted symlink after the link-dest
// file was checked.
func (rt *Transfer) linkDestLink(ld LinkDest, name string) error {
	srcDir, err := ld.Root.Open(filepath.Dir(name))
	if err != nil {
		return err
	}
	defer srcDir.Close()
	dstDir, err := rt.DestRoot.Open(filepath.Dir(name))
	if err != nil {
		return err
	}
	defer dstDir.Close()
	base := filepath.Base(name)
	return unix.Linkat(int(srcDir.Fd()), base, int(dstDir.Fd()), base, 0)
}
