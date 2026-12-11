package app

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dundee/gdu/v5/internal/testapp"
	"github.com/dundee/gdu/v5/internal/testdev"
	"github.com/dundee/gdu/v5/internal/testdir"
	"github.com/dundee/gdu/v5/pkg/device"
	"github.com/stretchr/testify/assert"
)

type failingMountsGetter struct{}

func (failingMountsGetter) GetMounts() (device.Devices, error) {
	return nil, errors.New("no mount table")
}

func (failingMountsGetter) GetDevicesInfo() (device.Devices, error) {
	return nil, errors.New("no mount table")
}

func runAppWithStderr(flags *Flags, args []string, getter device.DevicesInfoGetter) (out, stderr string, err error) {
	outBuf := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	app := App{
		Flags:       flags,
		Args:        args,
		Writer:      outBuf,
		ErrWriter:   errBuf,
		TermApp:     testapp.CreateMockedApp(false),
		Getter:      getter,
		PathChecker: testdir.MockedPathChecker,
	}
	err = app.Run()
	return strings.TrimSpace(outBuf.String()), errBuf.String(), err
}

// nfsMountAt returns a getter reporting an NFS mount at test_dir/nested,
// at its real path as the OS mount table would.
func nfsMountAt(t *testing.T) testdev.DevicesInfoGetterMock {
	t.Helper()
	mountPoint, err := filepath.EvalSymlinks("test_dir/nested")
	assert.NoError(t, err)
	mountPoint, err = filepath.Abs(mountPoint)
	assert.NoError(t, err)
	return testdev.DevicesInfoGetterMock{Devices: device.Devices{
		{Name: "server:/share", MountPoint: mountPoint, Fstype: "nfs"},
	}}
}

func TestSkipsNestedNetworkMountByDefault(t *testing.T) {
	fin := testdir.CreateTestDir()
	defer fin()

	out, stderr, err := runAppWithStderr(
		&Flags{LogFile: "/dev/null"},
		[]string{"test_dir"},
		nfsMountAt(t),
	)

	assert.Nil(t, err)
	assert.NotContains(t, out, "nested")
	assert.Contains(t, stderr, "skipped network mount")
	assert.Contains(t, stderr, "(nfs)")
	assert.Contains(t, stderr, "--cross-network")
}

func TestCrossNetworkScansNetworkMount(t *testing.T) {
	fin := testdir.CreateTestDir()
	defer fin()

	out, stderr, err := runAppWithStderr(
		&Flags{LogFile: "/dev/null", CrossNetwork: true},
		[]string{"test_dir"},
		nfsMountAt(t),
	)

	assert.Nil(t, err)
	assert.Contains(t, out, "nested")
	assert.Empty(t, stderr)
}

func TestMountTableErrorDoesNotStopScan(t *testing.T) {
	fin := testdir.CreateTestDir()
	defer fin()

	out, _, err := runAppWithStderr(
		&Flags{LogFile: "/dev/null"},
		[]string{"test_dir"},
		failingMountsGetter{},
	)

	assert.Nil(t, err)
	assert.Contains(t, out, "nested")
}
