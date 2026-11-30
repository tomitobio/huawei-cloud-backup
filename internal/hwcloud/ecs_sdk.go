package hwcloud

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	ecs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2"
	ecsmodel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	ecsregion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/region"
)

type ecsSDK struct {
	c *ecs.EcsClient
}

// NewECSClient returns an ECS client authenticated with IAM AK/SK.
func NewECSClient(region, ak, sk string) (ECSClient, error) {
	if region == "" {
		return nil, fmt.Errorf("ecs: region is required")
	}
	if ak == "" || sk == "" {
		return nil, fmt.Errorf("ecs: access key and secret key are required")
	}
	reg, err := ecsregion.SafeValueOf(region)
	if err != nil {
		return nil, fmt.Errorf("ecs: %w", err)
	}
	cred := basic.NewCredentialsBuilder().WithAk(ak).WithSk(sk).Build()
	hc := ecs.EcsClientBuilder().WithCredential(cred).WithRegion(reg).Build()
	return &ecsSDK{c: ecs.NewEcsClient(hc)}, nil
}

func (s *ecsSDK) CreateInstance(ctx context.Context, o CreateInstanceOptions) (*Instance, error) {
	_ = ctx
	if o.Name == "" || o.ImageID == "" || o.FlavorID == "" || o.VPCID == "" || o.SubnetID == "" {
		return nil, fmt.Errorf("ecs: name, image, flavor, VPC and subnet are required")
	}
	volEnum := ecsmodel.GetPrePaidServerRootVolumeVolumetypeEnum()
	volType := volEnum.GPSSD
	switch strings.ToUpper(o.SystemDiskType) {
	case "SATA":
		volType = volEnum.SATA
	case "SAS":
		volType = volEnum.SAS
	case "SSD":
		volType = volEnum.SSD
	case "ESSD":
		volType = volEnum.ESSD
	case "GPSSD2":
		volType = volEnum.GPSSD2
	case "ESSD2":
		volType = volEnum.ESSD2
	}
	root := &ecsmodel.PrePaidServerRootVolume{Volumetype: volType}
	if o.RootDiskGB > 0 {
		sz := int32(o.RootDiskGB)
		root.Size = &sz
	}
	server := &ecsmodel.PrePaidServer{
		ImageRef: o.ImageID, FlavorRef: o.FlavorID, Name: o.Name, Vpcid: o.VPCID,
		Nics:       []ecsmodel.PrePaidServerNic{{SubnetId: &o.SubnetID}},
		RootVolume: root,
	}
	if o.AZ != "" {
		server.AvailabilityZone = &o.AZ
	}
	if o.SecurityGroupID != "" {
		server.SecurityGroups = &[]ecsmodel.PrePaidServerSecurityGroup{{Id: &o.SecurityGroupID}}
	}
	if o.AdminPass != "" {
		server.AdminPass = &o.AdminPass
	}
	if o.KeyName != "" {
		server.KeyName = &o.KeyName
	}
	if o.UserData != "" {
		encoded := base64.StdEncoding.EncodeToString([]byte(o.UserData))
		server.UserData = &encoded
	}
	if o.EIPBandwidthMbps > 0 {
		size := int32(o.EIPBandwidthMbps)
		bandwidth := ecsmodel.GetPrePaidServerEipBandwidthSharetypeEnum().PER
		server.Publicip = &ecsmodel.PrePaidServerPublicip{
			Eip: &ecsmodel.PrePaidServerEip{
				Iptype:    "5_bgp",
				Bandwidth: &ecsmodel.PrePaidServerEipBandwidth{Size: &size, Sharetype: bandwidth},
			},
		}
	}
	resp, err := s.c.CreateServers(&ecsmodel.CreateServersRequest{
		Body: &ecsmodel.CreateServersRequestBody{Server: server},
	})
	if err != nil {
		return nil, fmt.Errorf("ecs create server: %w", err)
	}
	id := ""
	if resp.ServerIds != nil && len(*resp.ServerIds) > 0 {
		id = (*resp.ServerIds)[0]
	}
	return &Instance{ID: id, Name: o.Name, FlavorID: o.FlavorID, Region: string(o.Region), AZ: o.AZ, Status: "creating"}, nil
}

func (s *ecsSDK) Instance(ctx context.Context, id string) (*Instance, error) {
	_ = ctx
	resp, err := s.c.ShowServer(&ecsmodel.ShowServerRequest{ServerId: id})
	if err != nil {
		return nil, fmt.Errorf("ecs show server: %w", err)
	}
	out := &Instance{ID: id}
	if resp.Server != nil {
		out.ID = resp.Server.Id
		out.Name = resp.Server.Name
		out.Status = resp.Server.Status
		out.AZ = resp.Server.OSEXTAZavailabilityZone
		if resp.Server.Flavor != nil {
			out.FlavorID = resp.Server.Flavor.Id
		}
	}
	return out, nil
}

func (s *ecsSDK) DeleteInstance(ctx context.Context, id string) error {
	_ = ctx
	deletePublic := true
	deleteVolume := true
	_, err := s.c.DeleteServers(&ecsmodel.DeleteServersRequest{
		Body: &ecsmodel.DeleteServersRequestBody{
			Servers:        []ecsmodel.ServerId{{Id: id}},
			DeletePublicip: &deletePublic,
			DeleteVolume:   &deleteVolume,
		},
	})
	if err != nil {
		return fmt.Errorf("ecs delete server: %w", err)
	}
	return nil
}
