package hwcloud

import (
	"errors"
	"fmt"
)

// DiskSpec is a disk the recovered machine needs, derived from a backup's
// disk layout (see internal/sysbackup.RestorePlan). The hwcloud package keeps
// its own minimal type so it stays decoupled from the backup engine.
type DiskSpec struct {
	Name    string
	SizeGiB int
	Type    string // EVS volume type (e.g. "SSD", "SAS", "GPSSD")
}

// RecoveryStep is one ordered action in a recovery plan.
type RecoveryStep struct {
	Action      string            `json:"action"` // create-instance | create-volume | attach-volume | restore-data | detach-volume | boot-instance | validate
	Target      string            `json:"target"`
	Description string            `json:"description"`
	Params      map[string]string `json:"params,omitempty"`
}

// RecoveryPlan is an ordered plan to rebuild a machine on Huawei Cloud ECS.
type RecoveryPlan struct {
	Region  Region         `json:"region"`
	AZ      string         `json:"az"`
	Flavor  string         `json:"flavor"`
	ImageID string         `json:"image_id"` // recovery environment image
	Steps   []RecoveryStep `json:"steps"`
	Notes   []string       `json:"notes,omitempty"`
}

// PreflightRecovery validates a recovery request without calling any Huawei
// Cloud API: the disks must be well-formed and the region must not be known to
// lack a required feature. Unknown availability is allowed (it must be
// validated live).
func PreflightRecovery(region Region, disks []DiskSpec) error {
	if region == "" {
		return errors.New("recovery: no region given")
	}
	if len(disks) == 0 {
		return errors.New("recovery: no disks to recover")
	}
	for _, d := range disks {
		if d.SizeGiB <= 0 {
			return fmt.Errorf("recovery: disk %q has an invalid size (%d GiB)", d.Name, d.SizeGiB)
		}
	}
	if err := RequireFeature(region, FeatureECS); err != nil {
		return err
	}
	if err := RequireFeature(region, FeatureEVS); err != nil {
		return err
	}
	return nil
}

// PlanRecovery builds an ordered recovery plan for the intended workflow:
// start a recovery environment, create and attach the target EVS disks,
// restore the data, detach them, and boot the rebuilt machine.
//
// It performs no cloud calls; it is the orchestrator's blueprint and is safe
// to compute (and show to an operator) before anything is created.
func PlanRecovery(region Region, az, flavor, imageID string, disks []DiskSpec) (*RecoveryPlan, error) {
	if err := PreflightRecovery(region, disks); err != nil {
		return nil, err
	}
	if flavor == "" {
		return nil, errors.New("recovery: no ECS flavor given")
	}
	if imageID == "" {
		return nil, errors.New("recovery: no recovery image given")
	}
	p := &RecoveryPlan{Region: region, AZ: az, Flavor: flavor, ImageID: imageID}

	p.Steps = append(p.Steps, RecoveryStep{
		Action: "create-instance", Target: "recovery-ecs",
		Description: "Create the temporary recovery ECS from the recovery image",
		Params: map[string]string{
			"flavor": flavor, "az": az, "image": imageID, "role": "recovery",
		},
	})
	for _, d := range disks {
		p.Steps = append(p.Steps, RecoveryStep{
			Action: "create-volume", Target: d.Name,
			Description: fmt.Sprintf("Create EVS volume %q (%d GiB, %s)", d.Name, d.SizeGiB, d.Type),
			Params: map[string]string{
				"name": d.Name, "size_gib": fmt.Sprint(d.SizeGiB), "type": d.Type, "az": az,
			},
		})
		p.Steps = append(p.Steps, RecoveryStep{
			Action: "attach-volume", Target: d.Name,
			Description: fmt.Sprintf("Attach volume %q to the recovery ECS", d.Name),
			Params:      map[string]string{"volume": d.Name, "server": "recovery-ecs"},
		})
	}
	p.Steps = append(p.Steps, RecoveryStep{
		Action: "restore-data", Target: "recovery-ecs",
		Description: "Download the backup chain from OBS and reconstruct disks/partitions/file systems, repairing the bootloader",
	})
	for _, d := range disks {
		p.Steps = append(p.Steps, RecoveryStep{
			Action: "detach-volume", Target: d.Name,
			Description: fmt.Sprintf("Detach volume %q from the recovery ECS", d.Name),
			Params:      map[string]string{"volume": d.Name, "server": "recovery-ecs"},
		})
	}
	p.Steps = append(p.Steps,
		RecoveryStep{
			Action: "boot-instance", Target: "recovered-ecs",
			Description: "Create the replacement ECS booting from the restored volumes and start it",
			Params:      map[string]string{"flavor": flavor, "az": az, "volumes": fmt.Sprint(len(disks))},
		},
		RecoveryStep{
			Action: "validate", Target: "recovered-ecs",
			Description: "Validate the recovered machine (boot, network, services) and document the result",
		},
	)
	p.Notes = append(p.Notes,
		"Steps are executed by the orchestrator; no step is performed by this function.",
		"Validated only after a real full-machine restoration on Huawei Cloud ECS.",
	)
	return p, nil
}
