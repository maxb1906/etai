//go:build windows

package collect

import (
	"strings"

	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/winutil"
)

type win32Volume struct {
	DeviceID     string
	DriveLetter  *string
	Label        *string
	FileSystem   *string
	Capacity     *uint64
	FreeSpace    *uint64
	DriveType    uint32
	SystemVolume bool
	BootVolume   bool
}

type win32ShadowCopy struct {
	VolumeName  string
	InstallDate string
}

type systemVSS struct{}

// SystemVSS lit les volumes (Win32_Volume) et clichés (Win32_ShadowCopy) par WMI.
func SystemVSS() VSS { return systemVSS{} }

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func u64(p *uint64) uint64 {
	if p == nil {
		return 0
	}
	return *p
}

func (systemVSS) Read() ([]snapshot.Volume, []snapshot.Shadow, error) {
	var vols []win32Volume
	if err := winutil.WMIQuery("", "SELECT DeviceID, DriveLetter, Label, FileSystem, Capacity, FreeSpace, DriveType, SystemVolume, BootVolume FROM Win32_Volume WHERE DriveType = 3", &vols); err != nil {
		return nil, nil, err
	}
	var sc []win32ShadowCopy
	if err := winutil.WMIQuery("", "SELECT VolumeName, InstallDate FROM Win32_ShadowCopy", &sc); err != nil {
		return nil, nil, err
	}
	out := []snapshot.Volume{}
	for _, v := range vols {
		out = append(out, snapshot.Volume{ID: v.DeviceID, Letter: strings.TrimSuffix(str(v.DriveLetter), `\`), Label: str(v.Label),
			FileSystem: str(v.FileSystem), Capacity: u64(v.Capacity), Free: u64(v.FreeSpace), System: v.SystemVolume || v.BootVolume})
	}
	shadows := []snapshot.Shadow{}
	for _, s := range sc {
		t, err := ParseCIMDate(s.InstallDate)
		if err != nil {
			continue
		}
		shadows = append(shadows, snapshot.Shadow{Volume: s.VolumeName, Created: t})
	}
	return out, shadows, nil
}
