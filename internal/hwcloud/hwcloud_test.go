package hwcloud

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegionHelpers(t *testing.T) {
	if got := RegionFromAZ("la-south-2a"); got != "la-south-2" {
		t.Errorf("RegionFromAZ = %q, want la-south-2", got)
	}
	if got := RegionFromAZ("cn-north-4c"); got != "cn-north-4" {
		t.Errorf("RegionFromAZ = %q, want cn-north-4", got)
	}
	if got := RegionFromAZ(""); got != "" {
		t.Errorf("RegionFromAZ empty = %q", got)
	}
	if len(KnownRegions()) == 0 {
		t.Error("KnownRegions is empty")
	}
	// The initial target must exist.
	found := false
	for _, r := range KnownRegions() {
		if r == LASouth2 {
			found = true
		}
	}
	if !found {
		t.Error("LA-SOUTH-2 missing from KnownRegions")
	}
}

func TestFeatureStatusConservative(t *testing.T) {
	// Nothing has been validated on a real region yet: everything is Unknown,
	// and RequireFeature allows it (never claims support).
	if a := FeatureStatus(LASouth2, FeatureOBS); a != Unknown {
		t.Errorf("OBS in LA-SOUTH-2 = %v, want unknown", a)
	}
	if err := RequireFeature(LASouth2, FeatureECS); err != nil {
		t.Errorf("RequireFeature on unknown availability should pass: %v", err)
	}
	if err := RequireFeature("nowhere-1", FeatureEVS); err != nil {
		t.Errorf("unknown region should not hard-fail: %v", err)
	}
}

func TestIMDSFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openstack/latest/meta_data.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"uuid": "1234-uuid",
			"hostname": "ecs-1.local",
			"name": "ecs-1",
			"availability_zone": "la-south-2a",
			"meta": {"region_id": "la-south-2"}
		}`))
	}))
	defer srv.Close()

	c := &IMDSClient{BaseURL: srv.URL, HTTP: srv.Client()}
	md, err := c.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if md.InstanceID != "1234-uuid" || md.Region != "la-south-2" || md.AvailabilityZone != "la-south-2a" {
		t.Errorf("metadata = %+v", md)
	}
}

func TestIMDSDerivesRegionFromAZ(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"uuid":"x","availability_zone":"cn-north-4b","meta":{}}`))
	}))
	defer srv.Close()
	c := &IMDSClient{BaseURL: srv.URL, HTTP: srv.Client()}
	md, err := c.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if md.Region != "cn-north-4" {
		t.Errorf("derived region = %q, want cn-north-4", md.Region)
	}
}

func TestIMDSNoService(t *testing.T) {
	if _, err := (&IMDSClient{}).Fetch(context.Background()); err == nil {
		t.Fatal("expected an error without a metadata service")
	}
}

func TestPlanRecovery(t *testing.T) {
	disks := []DiskSpec{{Name: "system", SizeGiB: 40, Type: "GPSSD"}, {Name: "data", SizeGiB: 100, Type: "SSD"}}
	plan, err := PlanRecovery(LASouth2, "la-south-2a", "s6.large.2", "recovery-image-id", disks)
	if err != nil {
		t.Fatalf("PlanRecovery: %v", err)
	}
	// 1 create-instance + 2 create-volume + 2 attach + 1 restore + 2 detach +
	// 1 boot + 1 validate = 10.
	if len(plan.Steps) != 10 {
		t.Fatalf("steps = %d, want 10:\n%+v", len(plan.Steps), plan.Steps)
	}
	if plan.Steps[0].Action != "create-instance" || plan.Steps[len(plan.Steps)-1].Action != "validate" {
		t.Errorf("unexpected first/last step: %s / %s", plan.Steps[0].Action, plan.Steps[len(plan.Steps)-1].Action)
	}
	// Every disk must be created and attached.
	created, attached := 0, 0
	for _, s := range plan.Steps {
		switch s.Action {
		case "create-volume":
			created++
		case "attach-volume":
			attached++
		}
	}
	if created != 2 || attached != 2 {
		t.Errorf("created=%d attached=%d, want 2/2", created, attached)
	}
}

func TestPlanRecoveryValidation(t *testing.T) {
	if _, err := PlanRecovery(LASouth2, "la-south-2a", "s6.large.2", "img", nil); err == nil {
		t.Error("expected an error for no disks")
	}
	if _, err := PlanRecovery(LASouth2, "la-south-2a", "s6.large.2", "img", []DiskSpec{{Name: "x", SizeGiB: 0}}); err == nil {
		t.Error("expected an error for a zero-size disk")
	}
	if _, err := PlanRecovery(LASouth2, "la-south-2a", "", "img", []DiskSpec{{Name: "x", SizeGiB: 10}}); err == nil {
		t.Error("expected an error for no flavor")
	}
	if _, err := PlanRecovery(LASouth2, "la-south-2a", "s6.large.2", "", []DiskSpec{{Name: "x", SizeGiB: 10}}); err == nil {
		t.Error("expected an error for no recovery image")
	}
}

// fakeECS/fakeEVS show the interfaces are usable and testable with fakes.
type fakeECS struct{ created []CreateInstanceOptions }

func (f *fakeECS) Instance(_ context.Context, id string) (*Instance, error) {
	return &Instance{ID: id}, nil
}
func (f *fakeECS) CreateInstance(_ context.Context, o CreateInstanceOptions) (*Instance, error) {
	f.created = append(f.created, o)
	return &Instance{ID: "i-1", Name: o.Name}, nil
}
func (f *fakeECS) DeleteInstance(_ context.Context, _ string) error { return nil }

type fakeEVS struct{ volumes []CreateVolumeOptions }

func (f *fakeEVS) Volume(_ context.Context, id string) (*Volume, error) { return &Volume{ID: id}, nil }
func (f *fakeEVS) CreateVolume(_ context.Context, o CreateVolumeOptions) (*Volume, error) {
	f.volumes = append(f.volumes, o)
	return &Volume{ID: "v-" + o.Name, Name: o.Name, SizeGiB: o.SizeGiB}, nil
}
func (f *fakeEVS) AttachVolume(_ context.Context, _, _, _ string) error { return nil }
func (f *fakeEVS) DetachVolume(_ context.Context, _ string) error       { return nil }
func (f *fakeEVS) DeleteVolume(_ context.Context, _ string) error       { return nil }

func TestClientsAreInjectable(t *testing.T) {
	c := Clients{ECS: &fakeECS{}, EVS: &fakeEVS{}}
	inst, err := c.ECS.CreateInstance(context.Background(), CreateInstanceOptions{Name: "recovery-ecs"})
	if err != nil || inst.Name != "recovery-ecs" {
		t.Fatalf("CreateInstance: %v %v", inst, err)
	}
}
