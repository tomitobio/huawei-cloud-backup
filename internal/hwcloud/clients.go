package hwcloud

import "context"

// This file defines the modular, engine-independent client interfaces for the
// Huawei Cloud services used by recovery orchestration. Concrete
// implementations backed by the official SDKs (huaweicloud-sdk-go-v3) live
// outside the backup engine; keeping interfaces here means the orchestrator can
// be tested with fakes and the engine never depends on infrastructure APIs.

// Volume is an EVS volume.
type Volume struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Type       string `json:"type"`
	AZ         string `json:"az"`
	SizeGiB    int    `json:"size_gib"`
	InstanceID string `json:"instance_id,omitempty"` // attached to
	Device     string `json:"device,omitempty"`      // e.g. /dev/vdb
}

// CreateVolumeOptions describes an EVS volume to create.
type CreateVolumeOptions struct {
	Name    string
	SizeGiB int
	Type    string
	AZ      string
	Region  Region
}

// Instance is an ECS instance.
type Instance struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FlavorID string `json:"flavor_id"`
	Region   string `json:"region"`
	AZ       string `json:"az"`
	Status   string `json:"status"`
}

// CreateInstanceOptions describes an ECS instance to create.
type CreateInstanceOptions struct {
	Name      string
	FlavorID  string
	ImageID   string
	Region    Region
	AZ        string
	VolumeIDs []string
	// Network
	VPCID           string
	SubnetID        string
	SecurityGroupID string
	// Access
	AdminPass string
	KeyName   string
	// Root disk
	RootDiskGB     int
	SystemDiskType string // SATA, SAS, SSD, GPSSD, ESSD, ...
	// EIP bandwidth in Mbit/s (0 = no public IP)
	EIPBandwidthMbps int
	// UserData is cloud-init user data (plain text, base64-encoded before
	// sending) executed on first boot.
	UserData string
}

// ECSClient is the subset of the ECS API the platform uses.
type ECSClient interface {
	Instance(ctx context.Context, id string) (*Instance, error)
	CreateInstance(ctx context.Context, opts CreateInstanceOptions) (*Instance, error)
	DeleteInstance(ctx context.Context, id string) error
}

// EVSClient is the subset of the EVS API the platform uses.
type EVSClient interface {
	Volume(ctx context.Context, id string) (*Volume, error)
	CreateVolume(ctx context.Context, opts CreateVolumeOptions) (*Volume, error)
	AttachVolume(ctx context.Context, volumeID, instanceID, device string) error
	DetachVolume(ctx context.Context, volumeID string) error
	DeleteVolume(ctx context.Context, volumeID string) error
}

// Clients bundles the injected Huawei Cloud clients.
type Clients struct {
	ECS ECSClient
	EVS EVSClient
}
