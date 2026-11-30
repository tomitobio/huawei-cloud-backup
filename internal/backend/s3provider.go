package backend

import (
	"strings"

	"github.com/minio/minio-go/v7"
)

// S3-compatible providers differ in how buckets are addressed and signed.
// S3Profile keeps those differences in one place instead of scattering
// provider checks through the generic S3 backend, so the same backend code
// serves AWS, MinIO, Ceph and Huawei Cloud OBS.
//
// The important case for this project: Huawei Cloud OBS rejects path-style
// bucket addressing with "Virtual host domain is required while accessing a
// specific bucket", so its profile forces virtual-hosted-style requests
// (https://<bucket>.<endpoint>/<key>).
type S3Profile struct {
	// Name identifies the provider (used in messages and the repository
	// location string).
	Name string
	// Scheme is the URL scheme of the repository location ("s3" or "obs").
	Scheme string
	// Lookup is the bucket-addressing style the provider requires.
	Lookup minio.BucketLookupType
	// EndpointSuffixes match endpoints that must use this profile.
	EndpointSuffixes []string
	// RegionFromEndpoint derives the region from obs.<region>.<suffix>.
	RegionFromEndpoint bool
	// RequireContentMD5 sends Content-MD5 on uploads regardless of locking.
	RequireContentMD5 bool
	// Immutability names the immutability mechanism ("object-lock", "obs-worm").
	Immutability string
	// ForceHTTPS documents that the provider is intended to be used over TLS.
	ForceHTTPS bool
}

var (
	// profileGeneric is the default profile: unchanged upstream behavior for
	// AWS, MinIO, Ceph and other providers (minio-go picks the style).
	profileGeneric = S3Profile{
		Name:       "generic-s3",
		Scheme:     "s3",
		Lookup:     minio.BucketLookupAuto,
		ForceHTTPS: false,
	}

	// profileHuaweiOBS is the Huawei Cloud OBS profile. Virtual-hosted-style
	// addressing is mandatory; the region can be read from the endpoint.
	profileHuaweiOBS = S3Profile{
		Name:   "huawei-obs",
		Scheme: "obs",
		Lookup: minio.BucketLookupDNS, // virtual-hosted style
		EndpointSuffixes: []string{
			".myhuaweicloud.com",
			".myhuaweicloud.com.cn", // sovereign/regional variant
		},
		RegionFromEndpoint: true,
		RequireContentMD5:  true,
		Immutability:       "obs-worm",
		ForceHTTPS:         true,
	}
)

// hostOnly strips a port and lowercases a host.
func hostOnly(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.IndexByte(h, ':'); i >= 0 {
		h = h[:i]
	}
	return h
}

// profileForHost returns the profile for an endpoint host. Unknown hosts use
// the generic S3 profile, so existing providers are unaffected.
func profileForHost(host string) S3Profile {
	h := hostOnly(host)
	for _, p := range []S3Profile{profileHuaweiOBS} {
		for _, suf := range p.EndpointSuffixes {
			if strings.HasSuffix(h, suf) {
				return p
			}
		}
	}
	return profileGeneric
}

// regionFromOBSHost extracts the region from an OBS endpoint such as
// "obs.la-south-2.myhuaweicloud.com" -> "la-south-2". It returns "" when the
// endpoint carries no region (e.g. "obs.myhuaweicloud.com" or a private
// endpoint), in which case the region must be configured explicitly.
func regionFromOBSHost(host string) string {
	h := hostOnly(host)
	rest, ok := strings.CutPrefix(h, "obs.")
	if !ok {
		return ""
	}
	for _, suf := range []string{".myhuaweicloud.com.cn", ".myhuaweicloud.com", ".huaweicloud.com"} {
		if r, cut := strings.CutSuffix(rest, suf); cut {
			rest = r
			break
		}
	}
	if rest == "" || strings.Contains(rest, ".") {
		return ""
	}
	return rest
}
