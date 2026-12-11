package device

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNested(t *testing.T) {
	item := &Device{
		MountPoint: "/xxx",
	}
	nested := &Device{
		MountPoint: "/xxx/yyy",
	}
	notNested := &Device{
		MountPoint: "/zzz/yyy",
	}

	mounts := Devices{item, nested, notNested}

	mountsNested := GetNestedMountpointsPaths("/xxx", mounts)

	assert.Len(t, mountsNested, 1)
	assert.Equal(t, "/xxx/yyy", mountsNested[0])
}

func TestSortByName(t *testing.T) {
	item := &Device{
		Name: "/xxx",
	}
	nested := &Device{
		Name: "/xxx/yyy",
	}
	notNested := &Device{
		Name: "/zzz/yyy",
	}

	devices := Devices{item, nested, notNested}

	sort.Sort(sort.Reverse(ByName(devices)))

	assert.Equal(t, "/zzz/yyy", devices[0].Name)
	assert.Equal(t, "/xxx/yyy", devices[1].Name)
	assert.Equal(t, "/xxx", devices[2].Name)
}

func TestSortByUsedSize(t *testing.T) {
	item := &Device{
		Name: "xxx",
		Size: 1e12,
		Free: 1e3,
	}
	nested := &Device{
		Name: "yyy",
		Size: 1e12,
		Free: 1e6,
	}
	notNested := &Device{
		Name: "zzz",
		Size: 1e12,
		Free: 1e12,
	}

	devices := Devices{item, nested, notNested}

	sort.Sort(ByUsedSize(devices))

	assert.Equal(t, "zzz", devices[0].Name)
	assert.Equal(t, "yyy", devices[1].Name)
	assert.Equal(t, "xxx", devices[2].Name)
}

func TestGetNestedNetworkMounts(t *testing.T) {
	mounts := Devices{
		{MountPoint: "/home/u", Fstype: "nfs"},               // the scanned path itself
		{MountPoint: "/home/u/OrbStack", Fstype: "nfs"},      // nested network mount
		{MountPoint: "/home/u/nas", Fstype: "smbfs"},         // nested network mount
		{MountPoint: "/home/u/remote", Fstype: "fuse.sshfs"}, // nested FUSE network mount
		{MountPoint: "/home/u/data", Fstype: "apfs"},         // nested local mount
		{MountPoint: "/home/uxx/share", Fstype: "nfs"},       // sibling sharing a prefix
		{MountPoint: "/mnt/share", Fstype: "nfs4"},           // outside the path
	}

	nested := GetNestedNetworkMounts("/home/u", mounts)

	paths := make([]string, 0, len(nested))
	for _, m := range nested {
		paths = append(paths, m.MountPoint)
	}
	assert.Equal(t, []string{"/home/u/OrbStack", "/home/u/nas", "/home/u/remote"}, paths)
}

func TestGetNestedNetworkMountsFromRoot(t *testing.T) {
	mounts := Devices{
		{MountPoint: "/", Fstype: "apfs"},
		{MountPoint: "/mnt/share", Fstype: "cifs"},
	}

	nested := GetNestedNetworkMounts("/", mounts)

	assert.Len(t, nested, 1)
	assert.Equal(t, "/mnt/share", nested[0].MountPoint)
}
