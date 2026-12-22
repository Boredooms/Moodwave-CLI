package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRelease serves one binary asset and its .sha256 file.
func fakeRelease(t *testing.T, payload []byte, published string) (*Release, Asset, func()) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/bin.sha256", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  moodwave-test\n", published)
	})
	srv := httptest.NewServer(mux)
	asset := Asset{Name: "moodwave-test", DownloadURL: srv.URL + "/bin"}
	rel := &Release{TagName: "v9.9.9", Assets: []Asset{asset, {Name: "moodwave-test.sha256", DownloadURL: srv.URL + "/bin.sha256"}}}
	return rel, asset, srv.Close
}

func TestInstallToVerifiesChecksumAndSwaps(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "moodwave")
	if err := os.WriteFile(exe, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	payload := bytes.Repeat([]byte("N"), minBinarySize+10)
	sum := sha256.Sum256(payload)

	// Correct checksum: the new binary replaces the old one.
	rel, asset, done := fakeRelease(t, payload, hex.EncodeToString(sum[:]))
	defer done()
	if err := installTo(context.Background(), rel, asset, bytes.NewReader(payload), exe, func(string) {}); err != nil {
		t.Fatalf("install failed: %v", err)
	}
	got, _ := os.ReadFile(exe)
	if !bytes.Equal(got, payload) {
		t.Fatalf("binary was not replaced")
	}
	for _, leftover := range []string{exe + ".new", exe + ".old"} {
		if _, err := os.Stat(leftover); err == nil {
			t.Errorf("%s left behind", leftover)
		}
	}
}

func TestInstallToRejectsBadDownloads(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "moodwave")
	original := []byte("working binary")
	if err := os.WriteFile(exe, original, 0o755); err != nil {
		t.Fatal(err)
	}
	payload := bytes.Repeat([]byte("N"), minBinarySize+10)

	// Wrong checksum: refused, original untouched.
	rel, asset, done := fakeRelease(t, payload, strings.Repeat("0", 64))
	defer done()
	err := installTo(context.Background(), rel, asset, bytes.NewReader(payload), exe, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	// Too small (e.g. an HTML error page): refused.
	err = installTo(context.Background(), rel, asset, strings.NewReader("<html>rate limited</html>"), exe, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "too small") {
		t.Fatalf("expected size rejection, got %v", err)
	}
	got, _ := os.ReadFile(exe)
	if !bytes.Equal(got, original) {
		t.Fatalf("original binary was modified after a rejected update")
	}
	if _, err := os.Stat(exe + ".new"); err == nil {
		t.Errorf("temporary download left behind")
	}
}

func TestFindAssetSkipsChecksumFiles(t *testing.T) {
	rel := &Release{Assets: []Asset{
		{Name: "checksums.txt"},
		{Name: "moodwave-windows-amd64.exe.sha256"},
		{Name: "moodwave-linux-amd64.sha256"},
		{Name: "moodwave-darwin-arm64.sha256"},
		{Name: "moodwave-windows-amd64.exe"},
		{Name: "moodwave-linux-amd64"},
		{Name: "moodwave-darwin-arm64"},
		{Name: "moodwave-darwin-amd64"},
		{Name: "moodwave-linux-arm64"},
		{Name: "moodwave-windows-arm64.exe"},
	}}
	a, err := findAsset(rel)
	if err != nil {
		t.Skip("no asset for this platform in the fixture")
	}
	if strings.HasSuffix(a.Name, ".sha256") || strings.HasSuffix(a.Name, ".txt") {
		t.Fatalf("picked checksum file %q", a.Name)
	}
}
