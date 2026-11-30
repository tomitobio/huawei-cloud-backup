package testutil

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// nowHTTP formats the current time as an HTTP date.
func nowHTTP() string { return time.Now().UTC().Format(http.TimeFormat) }

// OBSServer is an in-process Huawei-Cloud-OBS-compatible endpoint for tests.
// It speaks virtual-hosted-style addressing (the bucket is in the Host header,
// not the path), which is what OBS requires, and records every request so
// tests can assert how the client addressed the bucket.
//
// It is intentionally small: it implements only what the backup engine uses
// (HEAD bucket/object, PUT, GET incl. ranged reads, ListObjectsV2, DELETE).
type OBSServer struct {
	srv     *httptest.Server
	mu      sync.Mutex
	objects map[string][]byte
	reqs    []OBSRequest
}

// OBSRequest is one request the server received.
type OBSRequest struct {
	Method   string
	URLHost  string
	Path     string
	RawQuery string
	Scheme   string // "http" or "https"
}

// StartOBSServer starts a plain-HTTP OBS server.
func StartOBSServer() *OBSServer { return startOBSServer(false) }

// StartOBSServerTLS starts an HTTPS OBS server.
func StartOBSServerTLS() *OBSServer { return startOBSServer(true) }

func startOBSServer(tls bool) *OBSServer {
	s := &OBSServer{objects: map[string][]byte{}}
	h := http.HandlerFunc(s.serve)
	if tls {
		s.srv = httptest.NewTLSServer(h)
	} else {
		s.srv = httptest.NewServer(h)
	}
	return s
}

// Endpoint returns a real-looking OBS endpoint to put in an obs:// location.
// The client resolves it through Transport, which redirects to the test server.
func (s *OBSServer) Endpoint() string { return "obs.la-south-2.myhuaweicloud.com" }

// Transport returns an http.RoundTripper that sends every request to the test
// server while keeping the original (virtual-hosted) Host header.
func (s *OBSServer) Transport() http.RoundTripper {
	dial := strings.TrimPrefix(s.srv.URL, "http://")
	dial = strings.TrimPrefix(dial, "https://")
	base := http.DefaultTransport
	if s.srv.TLS != nil {
		base = s.srv.Client().Transport
	}
	return &hostRewriteTransport{dial: dial, base: base}
}

// Requests returns a copy of the requests received so far.
func (s *OBSServer) Requests() []OBSRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]OBSRequest, len(s.reqs))
	copy(out, s.reqs)
	return out
}

// Object returns a stored object (decoded).
func (s *OBSServer) Object(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.objects[key]
	return b, ok
}

// Close stops the server.
func (s *OBSServer) Close() { s.srv.Close() }

func (s *OBSServer) serve(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	s.mu.Lock()
	s.reqs = append(s.reqs, OBSRequest{Method: r.Method, URLHost: r.Host, Path: r.URL.Path, RawQuery: r.URL.RawQuery, Scheme: scheme})
	s.mu.Unlock()

	key := strings.TrimPrefix(r.URL.Path, "/")
	switch r.Method {
	case http.MethodHead:
		if key == "" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if b, ok := s.get(key); ok {
			w.Header().Set("Content-Length", strconv.Itoa(len(b)))
			w.Header().Set("ETag", `"etag-`+key+`"`)
			w.Header().Set("Last-Modified", nowHTTP())
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)

	case http.MethodPut:
		raw, _ := io.ReadAll(r.Body)
		if key == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.put(key, decodeAWSchunked(raw))
		w.Header().Set("ETag", `"etag-`+key+`"`)
		w.WriteHeader(http.StatusOK)

	case http.MethodGet:
		if r.URL.Query().Get("list-type") == "2" {
			s.list(w, r.URL.Query().Get("prefix"))
			return
		}
		b, ok := s.get(key)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code><Message>not found</Message></Error>`))
			return
		}
		w.Header().Set("Last-Modified", nowHTTP())
		w.Header().Set("Accept-Ranges", "bytes")
		if rng := r.Header.Get("Range"); rng != "" {
			start, end, ok := parseRange(rng, int64(len(b)))
			if !ok {
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(b)))
			w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(b[start : end+1])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(b)

	case http.MethodDelete:
		s.del(key)
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *OBSServer) get(k string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.objects[k]
	return b, ok
}

func (s *OBSServer) put(k string, b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[k] = b
}

func (s *OBSServer) del(k string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, k)
}

func (s *OBSServer) list(w http.ResponseWriter, prefix string) {
	s.mu.Lock()
	keys := make([]string, 0, len(s.objects))
	for k := range s.objects {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	sizes := make([]int, len(keys))
	for i, k := range keys {
		sizes[i] = len(s.objects[k])
	}
	s.mu.Unlock()

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">`)
	b.WriteString(`<Name>demos-tobio</Name><Prefix>` + xmlEscape(prefix) + `</Prefix>`)
	b.WriteString(`<KeyCount>` + strconv.Itoa(len(keys)) + `</KeyCount><MaxKeys>1000</MaxKeys><IsTruncated>false</IsTruncated>`)
	for i, k := range keys {
		b.WriteString(`<Contents><Key>` + xmlEscape(k) + `</Key><LastModified>2026-01-01T00:00:00.000Z</LastModified>`)
		b.WriteString(`<ETag>"etag"</ETag><Size>` + strconv.Itoa(sizes[i]) + `</Size><StorageClass>STANDARD</StorageClass></Contents>`)
	}
	b.WriteString(`</ListBucketResult>`)
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// hostRewriteTransport sends every request to a fixed test server while
// keeping the original host (the virtual-hosted name) for inspection.
type hostRewriteTransport struct {
	dial string
	base http.RoundTripper
}

func (t *hostRewriteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	orig := r.URL.Host
	r2 := r.Clone(r.Context())
	r2.URL.Host = t.dial
	r2.Host = orig
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r2)
}

// decodeAWSchunked removes AWS chunked-signing framing that minio-go uses for
// streaming uploads ("<hexsize>;chunk-signature=...\r\n<data>\r\n" ...).
func decodeAWSchunked(b []byte) []byte {
	if !bytes.Contains(b, []byte(";chunk-signature=")) {
		return b
	}
	var out []byte
	for {
		nl := bytes.Index(b, []byte("\r\n"))
		if nl < 0 {
			break
		}
		head := string(b[:nl])
		b = b[nl+2:]
		sizeHex := head
		if i := strings.IndexByte(head, ';'); i >= 0 {
			sizeHex = head[:i]
		}
		n, err := strconv.ParseInt(strings.TrimSpace(sizeHex), 16, 64)
		if err != nil || n <= 0 {
			break
		}
		if int64(len(b)) < n {
			break
		}
		out = append(out, b[:n]...)
		b = b[n:]
		if bytes.HasPrefix(b, []byte("\r\n")) {
			b = b[2:]
		}
	}
	return out
}

// parseRange parses "bytes=start-end" (end optional) against size.
func parseRange(spec string, size int64) (int64, int64, bool) {
	spec = strings.TrimPrefix(spec, "bytes=")
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	start, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, false
	}
	end := size - 1
	if strings.TrimSpace(parts[1]) != "" {
		e, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil || e < start {
			return 0, 0, false
		}
		if e < end {
			end = e
		}
	}
	return start, end, true
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// readAll reads and closes a request body.
func readAll(r interface{ Read([]byte) (int, error) }) ([]byte, error) {
	var buf bytes.Buffer
	_, err := buf.ReadFrom(readerFunc(r.Read))
	return buf.Bytes(), err
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }
