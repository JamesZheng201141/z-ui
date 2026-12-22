package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateReleaseVersion(t *testing.T) {
	for _, version := range []string{"v1.0", "v26.11.9", "v1.0.0-beta.1"} {
		if err := validateReleaseVersion(version); err != nil {
			t.Fatalf("expected %q to be valid: %v", version, err)
		}
	}
	for _, version := range []string{"", "1.0", "../v1.0", "v1.0/../../bad"} {
		if err := validateReleaseVersion(version); err == nil {
			t.Fatalf("expected %q to be rejected", version)
		}
	}
}

func TestStagedFileReplacesTargetOnlyAfterCommit(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(source, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}

	staged, err := stageFileCopy(source, target, 0755)
	if err != nil {
		t.Fatal(err)
	}
	oldContent, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(oldContent) != "old" {
		t.Fatalf("target changed before commit: %q", oldContent)
	}
	if err = commitStagedFiles([]stagedFile{staged}); err != nil {
		t.Fatal(err)
	}
	newContent, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(newContent) != "new" {
		t.Fatalf("target was not replaced: %q", newContent)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0755 {
		t.Fatalf("unexpected target mode: %o", info.Mode().Perm())
	}
}
