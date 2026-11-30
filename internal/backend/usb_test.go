package backend

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestResolveUSB(t *testing.T) {
	vols := []Volume{{"System", `C:\`}, {"HCBBACKUP2", filepath.FromSlash("/media/bz2")}, {"Photos", `F:\`}}
	listVolumesFn = func() ([]Volume, error) { return vols, nil }
	defer func() { listVolumesFn = listVolumes }()

	dir, loc, err := ResolveUSB("usb://bzbackup*/Huawei Cloud Backup/pc1_ab")
	if err != nil || dir != filepath.Join(filepath.FromSlash("/media/bz2"), "Huawei Cloud Backup", "pc1_ab") || loc != "usb://HCBBACKUP2/Huawei Cloud Backup/pc1_ab" {
		t.Fatalf("resolve: %q %q %v", dir, loc, err)
	}
	if _, _, err := ResolveUSB("usb://HCBBACKUP1/Huawei Cloud Backup/pc1_ab"); !errors.Is(err, ErrNoDisk) {
		t.Errorf("other disk: %v", err)
	}
	vols = append(vols, Volume{"HCBBACKUP3", `G:\`})
	if _, _, err := ResolveUSB("usb://HCBBACKUP*/x"); err == nil {
		t.Error("two matching disks accepted")
	}
	if USBLabel("usb://HCBBACKUP2/Huawei Cloud Backup/x") != "HCBBACKUP2" {
		t.Error("label")
	}
}
