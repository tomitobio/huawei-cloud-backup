package server

import "testing"

// A search result only counts for the storage that was searched.
func TestScanBase(t *testing.T) {
	local := Target{Kind: "local", URL: `D:\Backups`}
	usb := Target{Kind: "usb", URL: "usb://HCBBACKUP*/Huawei Cloud Backup"}
	for _, c := range []struct {
		t    Target
		base string
		want bool
	}{
		{local, `D:\Backups`, true},
		{local, `C:\Windows`, false},
		{local, "", false},
		{usb, "usb://HCBBACKUP2/Huawei Cloud Backup", true},
		{usb, "usb://bzbackup1/Huawei Cloud Backup/", true},
		{usb, "usb://OTHERDISK/Huawei Cloud Backup", false},
		{usb, "usb://HCBBACKUP2/elsewhere", false},
		{usb, "sftp://evil/Huawei Cloud Backup", false},
		{usb, "usb://HCBBACKUP2/Huawei Cloud Backup?x=1", false},
	} {
		if got := scanBase(c.t, c.base); got != c.want {
			t.Errorf("%s %q: %v", c.t.Kind, c.base, got)
		}
	}
}
