package localfs

import (
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

var (
	ErrPathTraversal = errors.New("path traversal detected")
	ErrMountMismatch = errors.New("path outside mount")
)

func Resolve(root, mount, rawPath string) (target string, rel string, err error) {
	decoded, err := url.PathUnescape(rawPath)
	if err != nil {
		return "", "", ErrPathTraversal
	}
	if decoded == "" {
		decoded = "/"
	}
	mount = normalizeMount(mount)
	if decoded == mount {
		decoded += "/"
	}
	if decoded != mount && !strings.HasPrefix(decoded, mount+"/") {
		return "", "", ErrMountMismatch
	}

	suffix := strings.TrimPrefix(decoded, mount)
	if suffix == "" {
		suffix = "/"
	}
	if !strings.HasPrefix(suffix, "/") {
		suffix = "/" + suffix
	}

	for _, seg := range strings.Split(strings.TrimPrefix(suffix, "/"), "/") {
		if seg == ".." {
			return "", "", ErrPathTraversal
		}
	}

	cleaned := path.Clean(suffix)
	if cleaned == "." {
		cleaned = "/"
	}
	rel = strings.TrimPrefix(cleaned, "/")

	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	target = filepath.Clean(filepath.Join(rootAbs, filepath.FromSlash(rel)))
	if !isWithinRoot(rootAbs, target) {
		return "", "", ErrPathTraversal
	}
	return target, rel, nil
}

func isWithinRoot(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func normalizeMount(m string) string {
	if m == "" {
		return "/dav"
	}
	if !strings.HasPrefix(m, "/") {
		m = "/" + m
	}
	m = path.Clean(m)
	if m != "/" && strings.HasSuffix(m, "/") {
		m = strings.TrimSuffix(m, "/")
	}
	return m
}
