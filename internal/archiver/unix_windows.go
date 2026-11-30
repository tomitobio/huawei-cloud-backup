package archiver

import (
	"io/fs"

	"github.com/tomitobio/huawei-cloud-backup/internal/repo"
)

func unixMeta(string, fs.FileInfo) *repo.UnixMeta { return nil }

func deviceOf(fs.FileInfo) (uint64, bool) { return 0, false }
