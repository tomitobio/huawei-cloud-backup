// Package hwcloud holds the Huawei Cloud integrations: region awareness, the
// ECS instance metadata service, modular ECS/EVS client interfaces, and
// recovery planning.
//
// It is deliberately decoupled from the backup engine: it never imports
// internal/repo or internal/backend, so infrastructure APIs cannot leak into
// the engine and the engine's storage layer stays portable.
package hwcloud

import (
	"fmt"
	"sort"
	"strings"
)

// Region is a Huawei Cloud region identifier, e.g. "la-south-2".
type Region string

// Regions relevant to this project. The initial target is LA-SOUTH-2.
const (
	LASouth2 Region = "la-south-2" // Santiago (initial target)
	CNNorth4 Region = "cn-north-4" // Beijing-4
	CNEast2  Region = "cn-east-2"  // Shanghai-2
	APSE1    Region = "ap-southeast-1"
	APSE3    Region = "ap-southeast-3"
)

// KnownRegions lists the regions this project knows about.
func KnownRegions() []Region {
	rs := []Region{LASouth2, CNNorth4, CNEast2, APSE1, APSE3}
	sort.Slice(rs, func(i, j int) bool { return rs[i] < rs[j] })
	return rs
}

// Feature is a Huawei Cloud capability the platform may depend on.
type Feature string

const (
	FeatureOBS            Feature = "obs"              // object storage (S3 API)
	FeatureOBSVirtualHost Feature = "obs-virtual-host" // virtual-hosted addressing
	FeatureOBSWORM        Feature = "obs-worm"         // Object Lock / WORM
	FeatureIMDS           Feature = "ecs-imds"         // instance metadata service
	FeatureECS            Feature = "ecs"              // Elastic Cloud Server API
	FeatureEVS            Feature = "evs"              // Elastic Volume Service
	FeatureEVSSnapshot    Feature = "evs-snapshot"     // EVS snapshots
)

// Availability of a feature in a region.
type Availability int

const (
	Unknown Availability = iota // not yet verified in this region
	Supported
	Unsupported
)

func (a Availability) String() string {
	switch a {
	case Supported:
		return "supported"
	case Unsupported:
		return "unsupported"
	default:
		return "unknown"
	}
}

// compatibility is the region compatibility matrix. Entries are intentionally
// conservative: anything not verified on a real region stays Unknown. Update a
// cell only after validating it on Huawei Cloud.
var compatibility = map[Region]map[Feature]Availability{
	LASouth2: {
		FeatureOBS:            Unknown,
		FeatureOBSVirtualHost: Unknown,
		FeatureOBSWORM:        Unknown,
		FeatureIMDS:           Unknown,
		FeatureECS:            Unknown,
		FeatureEVS:            Unknown,
		FeatureEVSSnapshot:    Unknown,
	},
}

// FeatureStatus returns the recorded availability of a feature in a region.
// An unknown region or feature returns Unknown.
func FeatureStatus(r Region, f Feature) Availability {
	if m, ok := compatibility[r]; ok {
		if a, ok := m[f]; ok {
			return a
		}
	}
	return Unknown
}

// RequireFeature returns an error when the feature is known to be unsupported
// in the region. Unknown availability is allowed (callers may still try and
// report the result), but never claimed as supported.
func RequireFeature(r Region, f Feature) error {
	switch FeatureStatus(r, f) {
	case Unsupported:
		return fmt.Errorf("feature %s is not available in region %s", f, r)
	default:
		return nil
	}
}

// RegionFromAZ derives the region from an availability zone such as
// "la-south-2a" -> "la-south-2". It returns "" when it cannot.
func RegionFromAZ(az string) string {
	az = strings.ToLower(strings.TrimSpace(az))
	if az == "" {
		return ""
	}
	// Drop a single trailing zone letter (a, b, c, ...).
	if az[len(az)-1] >= 'a' && az[len(az)-1] <= 'z' {
		candidate := az[:len(az)-1]
		// A region ends in a digit; if the trimmed string ends in a digit it
		// looks like a region.
		if c := candidate[len(candidate)-1]; c >= '0' && c <= '9' {
			return candidate
		}
	}
	return ""
}
