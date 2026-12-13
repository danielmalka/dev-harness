package blindpack

import (
	"path/filepath"
	"strings"
)

// within reports whether p is inside top, both resolved through symlinks; a p that does not exist yet is resolved through
// its deepest existing ancestor.
func within(top, p string) (bool, error) {
	rtop, err := filepath.EvalSymlinks(top)
	if err != nil {
		return false, err
	}
	rest := ""
	for {
		real, err := filepath.EvalSymlinks(p)
		if err == nil {
			p = filepath.Join(real, rest)
			break
		}
		parent := filepath.Dir(p)
		if parent == p {
			return false, err
		}
		rest, p = filepath.Join(filepath.Base(p), rest), parent
	}
	rel, err := filepath.Rel(rtop, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}
