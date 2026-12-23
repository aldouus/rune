package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testArchive(t *testing.T) ([]byte, string) {
	t.Helper()
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	f, err := z.Create("include/RuneView.h")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("header")); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes(), fmt.Sprintf("%x", sha256.Sum256(data.Bytes()))
}

func TestInstallRejectsBadDownloads(t *testing.T) {
	archive, sum := testArchive(t)
	cache := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/changed":
			w.Write(archive[:len(archive)-1])
		case "/broken":
			w.Write([]byte("broken"))
		default:
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	for _, test := range []struct{ path, sum, message string }{
		{"/missing", sum, "404"},
		{"/changed", sum, "SHA-256 mismatch"},
		{"/broken", fmt.Sprintf("%x", sha256.Sum256([]byte("broken"))), "zip"},
	} {
		if _, err := install(cache, server.URL+test.path, test.sum); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Fatalf("%s: %v", test.path, err)
		}
	}
	if files, err := os.ReadDir(cache); err != nil || len(files) != 0 {
		t.Fatalf("partial download left in cache: %v, %v", files, err)
	}
}

func TestConcurrentInstallAndOfflineReuse(t *testing.T) {
	archive, sum := testArchive(t)
	cache := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(archive)
	}))
	defer server.Close()
	check := func() error {
		dir, err := install(cache, server.URL, sum)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, "include", "RuneView.h"))
		if err != nil || string(data) != "header" {
			return fmt.Errorf("incomplete install: %q, %v", data, err)
		}
		return nil
	}
	results := make(chan error, 4)
	for range cap(results) {
		go func() { results <- check() }()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	server.Close()
	if err := check(); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownTarget(t *testing.T) {
	if _, err := sdk("../unknown"); err == nil {
		t.Fatal("accepted an unknown target")
	}
}
