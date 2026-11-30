//go:build linux

package sysbackup

import (
	"errors"
	"fmt"
	"sort"

	"github.com/tomitobio/huawei-cloud-backup/internal/repo"
)

// RestorePlan describes what a system restore will create, computed purely
// from the backup's disk layout and a target size, without touching any
// device. It is a preflight for operators and, on Huawei Cloud, the basis for
// sizing a replacement EVS disk before it is created.
type RestorePlan struct {
	Disk          string             `json:"disk"`
	DiskSize      uint64             `json:"disk_size"` // size recorded in the backup
	TargetSize    uint64             `json:"target_size"`
	Table         string             `json:"table"`
	UEFI          bool               `json:"uefi"`
	OS            string             `json:"os"`
	RequiredBytes uint64             `json:"required_bytes"` // minimum target size
	Partitions    []PlannedPartition `json:"partitions"`
	FileSystems   []PlannedFS        `json:"filesystems"`
	Notes         []string           `json:"notes,omitempty"`
}

// PlannedPartition is one partition the restore will recreate.
type PlannedPartition struct {
	Number  int    `json:"number"`
	Device  string `json:"device"`
	Start   uint64 `json:"start"`
	Size    uint64 `json:"size"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

// PlannedFS is one file system (or swap area) the restore will recreate.
type PlannedFS struct {
	Device     string `json:"device"`
	Type       string `json:"type"`
	UUID       string `json:"uuid"`
	Label      string `json:"label,omitempty"`
	MountPoint string `json:"mount_point,omitempty"`
	Size       uint64 `json:"size"`
	Used       uint64 `json:"used,omitempty"`
}

// PlanRestore computes a RestorePlan for the given disk (diskName "" means the
// single disk of the backup) on a target of targetSize bytes (0 means "the
// size recorded in the backup"). It returns an error when the backup has no
// usable layout or the target is too small.
func PlanRestore(lay *repo.SystemLayout, diskName string, targetSize uint64) (*RestorePlan, error) {
	if lay == nil || len(lay.Disks) == 0 {
		return nil, errors.New("the backup has no disk layout")
	}
	var disk *repo.SystemDisk
	if diskName == "" {
		if len(lay.Disks) > 1 {
			return nil, fmt.Errorf("the system used %d disks; restoring systems spread over several disks is not supported yet", len(lay.Disks))
		}
		disk = &lay.Disks[0]
	} else {
		for i := range lay.Disks {
			if lay.Disks[i].Name == diskName {
				disk = &lay.Disks[i]
			}
		}
		if disk == nil {
			return nil, fmt.Errorf("the backup has no disk %s", diskName)
		}
	}
	if len(disk.Partitions) == 0 {
		return nil, errors.New("the disk has no partitions")
	}

	parts := append([]repo.SystemPartition(nil), disk.Partitions...)
	sort.Slice(parts, func(i, j int) bool { return parts[i].Number < parts[j].Number })

	fsByDev := map[string]repo.SystemFS{}
	for _, f := range lay.FileSystems {
		fsByDev[f.Device] = f
	}
	nameFor := func(p repo.SystemPartition) string { return partDevName(disk.Name, p.Number) }
	minSize := func(p repo.SystemPartition) uint64 {
		if p.Content != "fs" {
			return p.Size
		}
		if f, ok := fsByDev[nameFor(p)]; ok {
			return max(f.Used+f.Used/5+256<<20, 512<<20)
		}
		return p.Size
	}

	// The last partition (by position on disk) absorbs size differences.
	last := parts[0]
	for _, p := range parts {
		if p.Start+p.Size > last.Start+last.Size {
			last = p
		}
	}
	required := last.Start + minSize(last) + 1<<20 // keep 1 MiB for the backup GPT

	plan := &RestorePlan{
		Disk: disk.Name, DiskSize: disk.Size, Table: disk.Table,
		UEFI: lay.UEFI, OS: lay.OS, RequiredBytes: required,
	}
	if targetSize == 0 {
		targetSize = disk.Size
	}
	plan.TargetSize = targetSize
	if targetSize < required {
		return nil, fmt.Errorf("target is too small: %s needed, %s available", human(required), human(targetSize))
	}

	// Size of the last partition on the target.
	avail := int64(targetSize) - int64(last.Start) - 1<<20 // #nosec G115 -- disk sizes below 2^63
	lastSize := last.Size
	switch {
	case avail < int64(last.Size)-64<<20: // #nosec G115
		lastSize = uint64(avail) &^ (1<<20 - 1) // #nosec G115
		plan.Notes = append(plan.Notes, fmt.Sprintf("partition %d shrunk from %s to %s to fit the target", last.Number, human(last.Size), human(lastSize)))
	case avail > int64(last.Size)+64<<20: // #nosec G115
		lastSize = uint64(avail) &^ (1<<20 - 1) // #nosec G115
		plan.Notes = append(plan.Notes, fmt.Sprintf("partition %d grown from %s to %s to use the target", last.Number, human(last.Size), human(lastSize)))
	}

	for _, p := range parts {
		sz := p.Size
		if p.Number == last.Number {
			sz = lastSize
		}
		plan.Partitions = append(plan.Partitions, PlannedPartition{
			Number: p.Number, Device: nameFor(p), Start: p.Start, Size: sz,
			Type: p.Type, Content: p.Content,
		})
	}
	for _, f := range lay.FileSystems {
		plan.FileSystems = append(plan.FileSystems, PlannedFS{
			Device: f.Device, Type: f.Type, UUID: f.UUID, Label: f.Label,
			MountPoint: f.MountPoint, Size: f.Size, Used: f.Used,
		})
	}
	return plan, nil
}
