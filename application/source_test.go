package application

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRootSetConfinesReadsAndWrites(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "input.menu"), []byte("input"), 0644); err != nil {
		t.Fatal(err)
	}
	roots := NewRootSet()
	defer roots.Close()
	if err := roots.AddWritable("mods", directory); err != nil {
		t.Fatalf("Add: %v", err)
	}
	source, err := roots.Resolve("mods", "input.menu")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	reader, err := source.Open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil || string(data) != "input" {
		t.Fatalf("read = %q, err=%v", data, err)
	}

	for _, unsafe := range []string{"../outside", `..\outside`, "/absolute", `\absolute`, `C:\absolute`, `C:relative`, `\\server\share`} {
		if _, err := roots.Resolve("mods", unsafe); err == nil || CodeOf(err) != CodeInvalidArgument {
			t.Fatalf("Resolve(%q) error = %v", unsafe, err)
		}
	}

	written, digest, err := roots.WriteFile(context.Background(), "mods", "nested/output.json", bytes.NewBufferString("first"), 64)
	if err != nil || written != 5 || len(digest) != 64 {
		t.Fatalf("WriteFile: written=%d digest=%q err=%v", written, digest, err)
	}
	written, _, err = roots.WriteFile(context.Background(), "mods", "nested/output.json", bytes.NewBufferString("replacement"), 64)
	if err != nil || written != int64(len("replacement")) {
		t.Fatalf("replace WriteFile: written=%d err=%v", written, err)
	}
	got, err := os.ReadFile(filepath.Join(directory, "nested", "output.json"))
	if err != nil || string(got) != "replacement" {
		t.Fatalf("rooted output = %q, err=%v", got, err)
	}
}

func TestRootSetWriteLimitDoesNotInstallPartialFile(t *testing.T) {
	directory := t.TempDir()
	roots := NewRootSet()
	defer roots.Close()
	if err := roots.AddWritable("mods", directory); err != nil {
		t.Fatal(err)
	}
	if _, _, err := roots.WriteFile(context.Background(), "mods", "too-large.bin", bytes.NewReader(make([]byte, 65)), 64); CodeOf(err) != CodeResourceExhausted {
		t.Fatalf("WriteFile error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "too-large.bin")); !os.IsNotExist(err) {
		t.Fatalf("partial destination exists: %v", err)
	}
}

func TestRootSetReadOnlyRootRejectsWritesAndPreservesDestination(t *testing.T) {
	directory := t.TempDir()
	destination := filepath.Join(directory, "existing.bin")
	if err := os.WriteFile(destination, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	roots := NewRootSet()
	defer roots.Close()
	if err := roots.Add("read", directory); err != nil {
		t.Fatal(err)
	}
	if _, _, err := roots.WriteFile(context.Background(), "read", "existing.bin", bytes.NewReader([]byte("replacement")), 64); CodeOf(err) != CodePermissionDenied {
		t.Fatalf("read-only WriteFile error = %v", err)
	}
	got, err := os.ReadFile(destination)
	if err != nil || string(got) != "original" {
		t.Fatalf("read-only destination = %q, err=%v", got, err)
	}
}

func TestRootSetWriteRejectsNonRegularDestination(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "target"), 0755); err != nil {
		t.Fatal(err)
	}
	roots := NewRootSet()
	defer roots.Close()
	if err := roots.AddWritable("write", directory); err != nil {
		t.Fatal(err)
	}
	if _, _, err := roots.WriteFile(context.Background(), "write", "target", bytes.NewReader([]byte("x")), 16); CodeOf(err) != CodeInvalidArgument {
		t.Fatalf("directory destination error = %v", err)
	}
}
