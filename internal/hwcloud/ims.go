package hwcloud

import (
	"fmt"
	"strings"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	ims "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ims/v2"
	imsmodel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ims/v2/model"
	imsregion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ims/v2/region"
)

// IMSClient creates system disk images from files stored in OBS.
type IMSClient interface {
	// CreateImageFromOBS starts an asynchronous image creation and returns its job ID.
	CreateImageFromOBS(opts IMSCreateOptions) (string, error)
	// GetJob reports the status of an image creation job.
	GetJob(jobID string) (*IMSJob, error)
}

// IMSCreateOptions describes a system disk image built from an OBS object.
type IMSCreateOptions struct {
	Region      string
	Name        string
	Description string
	Bucket      string
	Object      string
	OSVersion   string
	MinDiskGB   int
	Firmware    string // "bios" (default) or "uefi"
}

// IMSJob is the state of an image creation job.
type IMSJob struct {
	Status  string // INIT, RUNNING, SUCCESS, FAIL
	ImageID string
	Error   string
	Percent float64
}

type imsSDK struct {
	c *ims.ImsClient
}

// NewIMSClient returns an IMS client authenticated with IAM AK/SK.
func NewIMSClient(region, ak, sk string) (IMSClient, error) {
	if region == "" {
		return nil, fmt.Errorf("ims: region is required")
	}
	if ak == "" || sk == "" {
		return nil, fmt.Errorf("ims: access key and secret key are required")
	}
	reg, err := imsregion.SafeValueOf(region)
	if err != nil {
		return nil, fmt.Errorf("ims: %w", err)
	}
	cred := basic.NewCredentialsBuilder().WithAk(ak).WithSk(sk).Build()
	hc := ims.ImsClientBuilder().WithCredential(cred).WithRegion(reg).Build()
	return &imsSDK{c: ims.NewImsClient(hc)}, nil
}

func (s *imsSDK) CreateImageFromOBS(o IMSCreateOptions) (string, error) {
	if o.Name == "" || o.Bucket == "" || o.Object == "" {
		return "", fmt.Errorf("ims: name, bucket and object are required")
	}
	name, desc := o.Name, o.Description
	imageURL := o.Bucket + ":" + o.Object
	osVersion := o.OSVersion
	if osVersion == "" {
		osVersion = "Ubuntu 24.04 server 64bit"
	}
	minDisk := int32(o.MinDiskGB)
	if minDisk <= 0 {
		minDisk = 40
	}
	typ := imsmodel.GetCreateImageRequestBodyTypeEnum().ECS
	arch := imsmodel.GetCreateImageRequestBodyArchitectureEnum().X86
	fwEnum := imsmodel.GetCreateImageRequestBodyHwFirmwareTypeEnum()
	fw := fwEnum.BIOS
	if strings.EqualFold(o.Firmware, "uefi") {
		fw = fwEnum.UEFI
	}
	req := &imsmodel.CreateImageRequest{Body: &imsmodel.CreateImageRequestBody{
		Name: &name, Description: &desc, ImageUrl: &imageURL, OsVersion: &osVersion,
		MinDisk: &minDisk, Type: &typ, Architecture: &arch, HwFirmwareType: &fw,
	}}
	resp, err := s.c.CreateImage(req)
	if err != nil {
		return "", fmt.Errorf("ims create image: %w", err)
	}
	if resp.JobId == nil || *resp.JobId == "" {
		return "", fmt.Errorf("ims create image: no job id returned")
	}
	return *resp.JobId, nil
}

func (s *imsSDK) GetJob(jobID string) (*IMSJob, error) {
	resp, err := s.c.ShowJob(&imsmodel.ShowJobRequest{JobId: jobID})
	if err != nil {
		return nil, fmt.Errorf("ims show job: %w", err)
	}
	j := &IMSJob{}
	if resp.Status != nil {
		j.Status = resp.Status.Value()
	}
	if resp.Entities != nil {
		if resp.Entities.ImageId != nil {
			j.ImageID = *resp.Entities.ImageId
		}
		if resp.Entities.Error != nil {
			j.Error = *resp.Entities.Error
		}
		if resp.Entities.ProcessPercent != nil {
			j.Percent = *resp.Entities.ProcessPercent
		}
	}
	if resp.FailReason != nil && j.Error == "" {
		j.Error = *resp.FailReason
	}
	return j, nil
}
