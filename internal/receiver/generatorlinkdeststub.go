//go:build !linux && !darwin

package receiver

import (
	"os"
	"path/filepath"
)

// linkDestLink creates a hard link from name in the link-dest directory ld to
// name in the destination. Without linkat(2), fall back to plain os.Link:
// the kernel re-resolves the full paths, so a concurrently inserted symlink
// could redirect them (TOCTOU). name is known to be local and the
// destination's parent directories were created through DestRoot.
func (rt *Transfer) linkDestLink(ld LinkDest, name string) error {
	return os.Link(filepath.Join(ld.Path, name), filepath.Join(rt.Dest, name))
}
