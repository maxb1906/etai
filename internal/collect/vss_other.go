//go:build !windows

package collect

import (
	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/winutil"
)

type noVSS struct{}

// SystemVSS n'est disponible que sous Windows.
func SystemVSS() VSS { return noVSS{} }

func (noVSS) Read() ([]snapshot.Volume, []snapshot.Shadow, error) {
	return nil, nil, winutil.ErrNotWindows
}
