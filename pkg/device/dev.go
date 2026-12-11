package device

import "strings"

// Device struct
type Device struct {
	Name       string
	MountPoint string
	Fstype     string
	Size       int64
	Free       int64
}

// GetUsage returns used size of device
func (d Device) GetUsage() int64 {
	return d.Size - d.Free
}

// DevicesInfoGetter is type for GetDevicesInfo function
type DevicesInfoGetter interface {
	GetMounts() (Devices, error)
	GetDevicesInfo() (Devices, error)
}

// Devices if slice of Device items
type Devices []*Device

// ByUsedSize sorts devices by used size
type ByUsedSize Devices

func (f ByUsedSize) Len() int      { return len(f) }
func (f ByUsedSize) Swap(i, j int) { f[i], f[j] = f[j], f[i] }
func (f ByUsedSize) Less(i, j int) bool {
	return f[i].GetUsage() < f[j].GetUsage()
}

// ByName sorts devices by device name
type ByName Devices

func (f ByName) Len() int      { return len(f) }
func (f ByName) Swap(i, j int) { f[i], f[j] = f[j], f[i] }
func (f ByName) Less(i, j int) bool {
	return f[i].Name < f[j].Name
}

// GetNestedMountpointsPaths returns paths of nested mount points
func GetNestedMountpointsPaths(path string, mounts Devices) []string {
	paths := make([]string, 0, len(mounts))

	for _, mount := range mounts {
		if strings.HasPrefix(mount.MountPoint, path) && mount.MountPoint != path {
			paths = append(paths, mount.MountPoint)
		}
	}
	return paths
}

// networkFstypes are filesystem types whose files live on another machine or VM.
// Scanning them is slow (every stat is a round trip) and their size is not
// usage of the scanned disk.
var networkFstypes = map[string]struct{}{
	"nfs":         {},
	"nfs4":        {},
	"smbfs":       {},
	"cifs":        {},
	"smb3":        {},
	"afpfs":       {},
	"webdav":      {},
	"davfs":       {},
	"9p":          {},
	"fuse.sshfs":  {},
	"fuse.rclone": {},
}

// IsNetworkFstype reports whether fstype is a network filesystem
func IsNetworkFstype(fstype string) bool {
	_, ok := networkFstypes[fstype]
	return ok
}

// GetNestedNetworkMounts returns network mounts strictly below path
func GetNestedNetworkMounts(path string, mounts Devices) Devices {
	prefix := strings.TrimSuffix(path, "/") + "/"
	nested := Devices{}

	for _, mount := range mounts {
		if strings.HasPrefix(mount.MountPoint, prefix) && IsNetworkFstype(mount.Fstype) {
			nested = append(nested, mount)
		}
	}
	return nested
}
