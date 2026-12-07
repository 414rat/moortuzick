//go:build !js

package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileReplacesExistingData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Moortuzick", "records.json")
	if err := writeFile(path, []byte("old records")); err != nil {
		t.Fatal(err)
	}
	want := []byte("{\"name\":\"Муртузик\",\"score\":1000}\n")
	if err := writeFile(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("saved data = %q, want %q", got, want)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "records.json" {
		t.Fatalf("temporary files left after saving: %v", entries)
	}
}

func TestFailedReplacementPreservesDestination(t *testing.T) {
	// An existing directory cannot be replaced by a file. Its contents must
	// survive a failed rename, and the newly written temporary file must go away.
	path := filepath.Join(t.TempDir(), "records.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(path, "keep")
	if err := os.WriteFile(marker, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(path, []byte("replacement")); err == nil {
		t.Fatal("saving over a directory unexpectedly succeeded")
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "original" {
		t.Fatalf("original data changed after a failed save: %q, %v", got, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "records.json" {
		t.Fatalf("temporary files left after a failed save: %v", entries)
	}
}
