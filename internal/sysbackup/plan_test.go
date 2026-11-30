//go:build linux

package sysbackup

import (
	"testing"

	"github.com/tomitobio/huawei-cloud-backup/internal/repo"
)

const (
	mib = 1 << 20
	gib = 1 << 30
)

func sampleLayout() *repo.SystemLayout {
	return &repo.SystemLayout{
		OS: "Ubuntu 24.04", Hostname: "ecs-1", UEFI: true, Arch: "x86_64",
		Disks: []repo.SystemDisk{{
			Name: "vda", Size: 20 * gib, Table: "gpt",
			Partitions: []repo.SystemPartition{
				{Number: 1, Start: 1 * mib, Size: 512 * mib, Type: "esp", Content: "fs"},
				{Number: 2, Start: 513 * mib, Size: 20*gib - 513*mib, Type: "linux", Content: "fs"},
			},
		}},
		FileSystems: []repo.SystemFS{
			{Device: "vda1", Type: "vfat", UUID: "ABCD-1234", MountPoint: "/boot/efi", Size: 512 * mib, Used: 30 * mib},
			{Device: "vda2", Type: "ext4", UUID: "aaaa-bbbb", MountPoint: "/", Size: 20*gib - 513*mib, Used: 5 * gib},
		},
	}
}

func TestPlanRestoreUsesRecordedSize(t *testing.T) {
	plan, err := PlanRestore(sampleLayout(), "", 0)
	if err != nil {
		t.Fatalf("PlanRestore: %v", err)
	}
	if plan.Disk != "vda" || len(plan.Partitions) != 2 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if plan.TargetSize != 20*gib {
		t.Errorf("target size = %d, want %d", plan.TargetSize, uint64(20*gib))
	}
	if plan.Partitions[1].Size != 20*gib-513*mib {
		t.Errorf("last partition size = %d", plan.Partitions[1].Size)
	}
	if plan.Partitions[0].Device != "vda1" || plan.Partitions[1].Device != "vda2" {
		t.Errorf("device names: %v", plan.Partitions)
	}
}

func TestPlanRestoreGrowsLastPartition(t *testing.T) {
	plan, err := PlanRestore(sampleLayout(), "vda", 40*gib)
	if err != nil {
		t.Fatalf("PlanRestore: %v", err)
	}
	if plan.Partitions[1].Size <= 20*gib-513*mib {
		t.Errorf("last partition should grow, got %d", plan.Partitions[1].Size)
	}
	if len(plan.Notes) == 0 {
		t.Error("expected a note about growing")
	}
}

func TestPlanRestoreShrinksLastPartitionToFit(t *testing.T) {
	// 8 GiB target: smaller than the recorded 20 GiB, but bigger than the
	// ~5.2 GiB the root file system needs.
	plan, err := PlanRestore(sampleLayout(), "vda", 8*gib)
	if err != nil {
		t.Fatalf("PlanRestore: %v", err)
	}
	if plan.Partitions[1].Size >= 20*gib-513*mib {
		t.Errorf("last partition should shrink, got %d", plan.Partitions[1].Size)
	}
	if plan.RequiredBytes > 8*gib {
		t.Errorf("required %d should fit in 8 GiB", plan.RequiredBytes)
	}
}

func TestPlanRestoreTooSmall(t *testing.T) {
	if _, err := PlanRestore(sampleLayout(), "vda", 4*gib); err == nil {
		t.Fatal("expected a too-small error for a 4 GiB target")
	}
}

func TestPlanRestoreUnknownDisk(t *testing.T) {
	if _, err := PlanRestore(sampleLayout(), "sdz", 20*gib); err == nil {
		t.Fatal("expected an error for an unknown disk")
	}
}

func TestPlanRestoreNoLayout(t *testing.T) {
	if _, err := PlanRestore(&repo.SystemLayout{}, "", 0); err == nil {
		t.Fatal("expected an error for a backup without disks")
	}
}
