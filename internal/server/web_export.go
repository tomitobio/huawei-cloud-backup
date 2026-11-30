package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/tomitobio/huawei-cloud-backup/internal/api"
)

// handleImageExport queues an image-export run: rebuild a Linux system
// backup as a qcow2 image in OBS.
func (s *Server) handleImageExport(w http.ResponseWriter, r *http.Request, _ string) {
	id, err := pathID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	back := fmt.Sprintf("/runs/%d", id)
	var size uint64
	if v := strings.TrimSpace(r.FormValue("size_gib")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1024 {
			redirectErr(w, r, back, fmt.Errorf("the image size must be between 1 and 1024 GiB"))
			return
		}
		size = uint64(n) << 30
	}
	o := api.ExportOptions{
		Name:      r.FormValue("name"),
		Format:    "qcow2",
		Uploader:  r.FormValue("uploader"),
		SizeBytes: size,
		KeepTemp:  r.FormValue("keep_temp") == "on",
	}
	rid, err := s.store.QueueImageExport(r.Context(), id, formID(r, "agent_id"), o)
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	s.audit(r, "export.image", "run #%d from backup #%d to %s", rid, id, o.Name)
	redirectMsg(w, r, fmt.Sprintf("/runs/%d", rid), "Image export queued.")
}
