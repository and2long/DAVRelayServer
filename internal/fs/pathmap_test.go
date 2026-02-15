package localfs

import "testing"

func TestResolve(t *testing.T) {
	root := t.TempDir()

	_, rel, err := Resolve(root, "/dav", "/dav")
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}
	if rel != "" {
		t.Fatalf("expected empty rel, got %q", rel)
	}

	_, rel, err = Resolve(root, "/dav", "/dav/a%20b.mp4")
	if err != nil {
		t.Fatalf("resolve file: %v", err)
	}
	if rel != "a b.mp4" {
		t.Fatalf("expected decoded rel, got %q", rel)
	}

	if _, _, err := Resolve(root, "/dav", "/dav/../../etc/passwd"); err != ErrPathTraversal {
		t.Fatalf("expected ErrPathTraversal, got %v", err)
	}
	if _, _, err := Resolve(root, "/dav", "/other/file"); err != ErrMountMismatch {
		t.Fatalf("expected ErrMountMismatch, got %v", err)
	}
}
