package hwcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultIMDS is the ECS instance metadata service address.
const DefaultIMDS = "http://169.254.169.254"

// InstanceMetadata is what the agent reads about its own ECS instance.
type InstanceMetadata struct {
	InstanceID       string `json:"instance_id"`
	Name             string `json:"name"`
	Region           string `json:"region"`
	AvailabilityZone string `json:"availability_zone"`
	MachineUUID      string `json:"machine_uuid"`
}

// IMDSClient reads ECS instance metadata. BaseURL and HTTP are injectable so
// tests can use a fake metadata server.
type IMDSClient struct {
	BaseURL string
	HTTP    *http.Client
	// Token, when set, is sent as X-Auth-Token (IMDS may require it).
	Token string
}

// NewIMDSClient returns a client for the real ECS metadata service.
func NewIMDSClient() *IMDSClient {
	return &IMDSClient{BaseURL: DefaultIMDS, HTTP: &http.Client{Timeout: 3 * time.Second}}
}

// metaDataJSON mirrors the fields we read from the OpenStack-style metadata
// document served by ECS.
type metaDataJSON struct {
	UUID             string `json:"uuid"`
	Hostname         string `json:"hostname"`
	Name             string `json:"name"`
	AvailabilityZone string `json:"availability_zone"`
	Meta             struct {
		RegionID string `json:"region_id"`
		Zone     string `json:"availability_zone"`
	} `json:"meta"`
}

// Fetch reads the instance metadata. It never calls the network when BaseURL is
// empty and always returns an error rather than partial data.
func (c *IMDSClient) Fetch(ctx context.Context) (*InstanceMetadata, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("ecs metadata: no metadata service configured")
	}
	httpc := c.HTTP
	if httpc == nil {
		httpc = &http.Client{Timeout: 3 * time.Second}
	}
	url := strings.TrimRight(c.BaseURL, "/") + "/openstack/latest/meta_data.json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("ecs metadata: %w", err)
	}
	if c.Token != "" {
		req.Header.Set("X-Auth-Token", c.Token)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ecs metadata: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ecs metadata: unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("ecs metadata: %w", err)
	}
	var md metaDataJSON
	if err := json.Unmarshal(body, &md); err != nil {
		return nil, fmt.Errorf("ecs metadata: parse: %w", err)
	}
	az := md.AvailabilityZone
	if az == "" {
		az = md.Meta.Zone
	}
	region := md.Meta.RegionID
	if region == "" {
		region = RegionFromAZ(az)
	}
	name := md.Name
	if name == "" {
		name = md.Hostname
	}
	return &InstanceMetadata{
		InstanceID:       md.UUID,
		Name:             name,
		Region:           region,
		AvailabilityZone: az,
		MachineUUID:      md.UUID,
	}, nil
}
