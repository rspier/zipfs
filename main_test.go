package main

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestZipFS(t *testing.T) {
	// 1. Create a test ZIP
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	
	files := []struct {
		Name, Body string
	}{
		{"hello.txt", "hello world"},
		{"subdir/nested.txt", "nested content"},
	}
	for _, file := range files {
		f, err := zw.Create(file.Name)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.Write([]byte(file.Body))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Create mount point
	mntDir := filepath.Join(t.TempDir(), "mnt")
	if err := os.Mkdir(mntDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 3. Run zipfs
	cmd := exec.Command("./zipfs", zipPath, mntDir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		// Clean up: unmount and kill
		exec.Command("fusermount", "-u", mntDir).Run()
		cmd.Process.Kill()
	}()

	// Wait for mount
	time.Sleep(1 * time.Second)

	// 4. Verify contents
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(mntDir, file.Name))
		if err != nil {
			t.Errorf("Failed to read %s: %v (stderr: %s)", file.Name, err, stderr.String())
			continue
		}
		if string(content) != file.Body {
			t.Errorf("Content mismatch for %s: expected %q, got %q", file.Name, file.Body, string(content))
		}
	}

	// Check directory structure
	entries, err := os.ReadDir(mntDir)
	if err != nil {
		t.Fatal(err)
	}
	foundHello := false
	foundSubdir := false
	for _, e := range entries {
		if e.Name() == "hello.txt" {
			foundHello = true
		}
		if e.Name() == "subdir" && e.IsDir() {
			foundSubdir = true
		}
	}
	if !foundHello || !foundSubdir {
		t.Errorf("Missing entries: hello=%v, subdir=%v", foundHello, foundSubdir)
	}
}
