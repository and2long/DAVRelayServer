package webdavhttp

import (
	"bytes"
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"davrelayserver/internal/config"
)

func TestRouterCoreFlows(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "video.mp4"), []byte("0123456789"))
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	cfg := config.Config{
		Listen:       "127.0.0.1:0",
		Root:         root,
		Mount:        "/dav",
		User:         "admin",
		Pass:         "pass",
		EnableDelete: false,
	}
	ts := httptest.NewServer(NewRouter(cfg, log.New(io.Discard, "", 0)))
	defer ts.Close()

	propReq, _ := http.NewRequest("PROPFIND", ts.URL+"/dav/", nil)
	propReq.Header.Set("Depth", "1")
	setBasic(propReq, "admin", "pass")
	propResp, err := http.DefaultClient.Do(propReq)
	if err != nil {
		t.Fatalf("propfind request: %v", err)
	}
	defer propResp.Body.Close()
	if propResp.StatusCode != 207 {
		t.Fatalf("expected 207, got %d", propResp.StatusCode)
	}
	body, _ := io.ReadAll(propResp.Body)
	if !bytes.Contains(body, []byte("video.mp4")) {
		t.Fatalf("propfind missing file, body=%s", string(body))
	}

	getReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/dav/video.mp4", nil)
	setBasic(getReq, "admin", "pass")
	getResp, err := http.DefaultClient.Do(getReq)
	if err != nil {
		t.Fatalf("get request: %v", err)
	}
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", getResp.StatusCode)
	}
	_ = getResp.Body.Close()

	rangeReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/dav/video.mp4", nil)
	rangeReq.Header.Set("Range", "bytes=2-5")
	setBasic(rangeReq, "admin", "pass")
	rangeResp, err := http.DefaultClient.Do(rangeReq)
	if err != nil {
		t.Fatalf("range get request: %v", err)
	}
	defer rangeResp.Body.Close()
	if rangeResp.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206, got %d", rangeResp.StatusCode)
	}
	rangeBody, _ := io.ReadAll(rangeResp.Body)
	if string(rangeBody) != "2345" {
		t.Fatalf("unexpected range body: %q", string(rangeBody))
	}

	headReq, _ := http.NewRequest(http.MethodHead, ts.URL+"/dav/video.mp4", nil)
	setBasic(headReq, "admin", "pass")
	headResp, err := http.DefaultClient.Do(headReq)
	if err != nil {
		t.Fatalf("head request: %v", err)
	}
	defer headResp.Body.Close()
	if headResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", headResp.StatusCode)
	}
	headBody, _ := io.ReadAll(headResp.Body)
	if len(headBody) != 0 {
		t.Fatalf("expected empty head body")
	}

	delReq, _ := http.NewRequest(http.MethodDelete, ts.URL+"/dav/video.mp4", nil)
	setBasic(delReq, "admin", "pass")
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete request: %v", err)
	}
	if delResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when delete disabled, got %d", delResp.StatusCode)
	}
	_ = delResp.Body.Close()
}

func TestDeleteEnabled(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "delete.me"), []byte("x"))
	cfg := config.Config{Root: root, Mount: "/dav", User: "u", Pass: "p", EnableDelete: true}
	ts := httptest.NewServer(NewRouter(cfg, log.New(io.Discard, "", 0)))
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/dav/delete.me", nil)
	setBasic(req, "u", "p")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("delete request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(root, "delete.me")); !os.IsNotExist(err) {
		t.Fatalf("file still exists or other err: %v", err)
	}
}

func setBasic(req *http.Request, user, pass string) {
	token := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
	req.Header.Set("Authorization", "Basic "+token)
}

func mustWriteFile(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatalf("write file %s: %v", p, err)
	}
}

func TestUnauthorized(t *testing.T) {
	root := t.TempDir()
	cfg := config.Config{Root: root, Mount: "/dav", User: "u", Pass: "p"}
	ts := httptest.NewServer(NewRouter(cfg, log.New(io.Discard, "", 0)))
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/dav/nope", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("WWW-Authenticate"), "Basic") {
		t.Fatalf("missing WWW-Authenticate")
	}
}
