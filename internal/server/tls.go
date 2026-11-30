package server

import "github.com/tomitobio/huawei-cloud-backup/internal/tlsutil"

// Certificate helpers, kept here for the server command.
var (
	LoadOrCreateCert = tlsutil.LoadOrCreateCert
	CertFingerprint  = tlsutil.CertFingerprint
)
