package main

import (
	"archive/zip"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const release = "go/v0.1.0"

// The Go module pins the assets. The download server cannot change the
// expected digest by replacing an archive and its accompanying checksum.
//
//go:embed SHA256SUMS
var checksums string

func sdk(target string) (string, error) {
	name := "rune-go-" + target + ".zip"
	for _, line := range strings.Split(checksums, "\n") {
		sum, asset, _ := strings.Cut(line, "  ")
		if asset != name {
			continue
		}
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		assetURL := "https://github.com/aldouus/rune/releases/download/" + url.PathEscape(release) + "/" + name
		return install(filepath.Join(cache, "rune-go", target), assetURL, sum)
	}
	return "", fmt.Errorf("no Rune SDK for %q in %s", target, release)
}

// A reader sees either a complete, verified SDK or no directory at all.
// Concurrent builds can publish the same digest in either order.
func install(cache, url, sum string) (string, error) {
	dir := filepath.Join(cache, sum)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir, nil
	}
	if err := os.MkdirAll(cache, 0700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(cache, ".download-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	fmt.Fprintln(os.Stderr, "Downloading", url)
	client := http.Client{Timeout: 3 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", url, resp.Status)
	}
	file, err := os.Create(filepath.Join(tmp, "sdk.zip"))
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, 128<<20))
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", hash.Sum(nil)) != sum {
		return "", fmt.Errorf("SHA-256 mismatch for %s", url)
	}
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return "", err
	}
	stage := filepath.Join(tmp, "sdk")
	if err := os.CopyFS(stage, archive); err != nil {
		return "", err
	}
	if err := os.Rename(stage, dir); err != nil {
		if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	return dir, nil
}
