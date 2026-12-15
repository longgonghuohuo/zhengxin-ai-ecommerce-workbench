package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateContextStorePersistsOutsidePublicRootAndRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	store := newPrivateContextStoreAt(root)
	file := contextFileHeader(t, "HR一面.mp3", "audio/mpeg", []byte("private interview"))

	publicURL, key, err := store.UploadFile(file, "10/41")
	if err != nil {
		t.Fatalf("UploadFile() error: %v", err)
	}
	if publicURL != "" {
		t.Fatalf("UploadFile() public URL = %q, want empty", publicURL)
	}
	if !strings.HasPrefix(key, "10/41/") {
		t.Fatalf("UploadFile() key = %q, want tenant/application prefix", key)
	}
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(key)))
	if err != nil {
		t.Fatalf("stat private file: %v", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("private file mode = %o, want no group/world permissions", info.Mode().Perm())
	}
	opened, err := store.OpenFile(key)
	if err != nil {
		t.Fatalf("OpenFile() error: %v", err)
	}
	_ = opened.Close()
	if _, err := store.OpenFile("../public.txt"); err == nil {
		t.Fatal("OpenFile() traversal error = nil")
	}
}
