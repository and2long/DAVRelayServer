package webdavhttp

import (
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"davrelayserver/internal/config"
	localfs "davrelayserver/internal/fs"
)

type Router struct {
	cfg    config.Config
	logger *log.Logger
}

func NewRouter(cfg config.Config, logger *log.Logger) http.Handler {
	return &Router{cfg: cfg, logger: logger}
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	rangeHit := false

	defer func() {
		if rt.logger == nil {
			return
		}
		clientIP := getClientIP(r)
		rt.logger.Printf("method=%s path=%s status=%d duration=%s range_hit=%t client_ip=%s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond), rangeHit, clientIP)
	}()

	if !rt.onMount(r.URL.Path) {
		http.NotFound(rec, r)
		return
	}
	if !checkBasicAuth(r, rt.cfg.User, rt.cfg.Pass) {
		if rt.logger != nil {
			rt.logger.Printf("SECURITY auth_failed path=%s ip=%s", r.URL.Path, getClientIP(r))
		}
		writeUnauthorized(rec)
		return
	}

	switch r.Method {
	case "PROPFIND":
		rt.handlePROPFIND(rec, r)
	case http.MethodGet:
		rangeHit = rt.handleGETHEAD(rec, r, false)
	case http.MethodHead:
		rangeHit = rt.handleGETHEAD(rec, r, true)
	case http.MethodDelete:
		rt.handleDELETE(rec, r)
	default:
		http.Error(rec, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (rt *Router) resolvePath(urlPath string) (target, rel string, status int, ok bool) {
	target, rel, err := localfs.Resolve(rt.cfg.Root, rt.cfg.Mount, urlPath)
	if err == nil {
		return target, rel, 0, true
	}
	if errors.Is(err, localfs.ErrMountMismatch) {
		return "", "", http.StatusNotFound, false
	}
	if errors.Is(err, localfs.ErrPathTraversal) {
		if rt.logger != nil {
			rt.logger.Printf("SECURITY path_traversal path=%s", urlPath)
		}
		return "", "", http.StatusForbidden, false
	}
	return "", "", http.StatusInternalServerError, false
}

func (rt *Router) onMount(p string) bool {
	if p == rt.cfg.Mount || p == rt.cfg.Mount+"/" {
		return true
	}
	return strings.HasPrefix(p, rt.cfg.Mount+"/")
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
