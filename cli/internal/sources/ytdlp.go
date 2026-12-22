package sources

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ytDlpStaleAfter is how old the yt-dlp copy Moodwave downloaded may get
// before it is refreshed with `yt-dlp -U`.
const ytDlpStaleAfter = 14 * 24 * time.Hour

var (
	ytDlpUpdateMu   sync.Mutex
	ytDlpLastUpdate time.Time
	ytDlpUpdating   chan struct{} // non-nil while an update is in flight
)

// isManagedYtDlp reports whether path is the copy Moodwave downloaded into
// its own cache directory (as opposed to one the user installed).
func isManagedYtDlp(path string) bool {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return false
	}
	return filepath.Dir(path) == filepath.Join(cacheDir, "moodwave")
}

// startYtDlpUpdate runs `yt-dlp -U` in the background (the standalone builds
// update themselves in place) and returns a channel closed when it finishes.
// Concurrent callers share one update, and a new one is not started within 10
// minutes of the last so a permanently broken video cannot trigger an update
// on every retry. The update is detached from any caller's context: if the
// caller gives up waiting, it still completes for the next track.
func startYtDlpUpdate(path string) <-chan struct{} {
	ytDlpUpdateMu.Lock()
	defer ytDlpUpdateMu.Unlock()
	if ytDlpUpdating != nil {
		return ytDlpUpdating
	}
	if !ytDlpLastUpdate.IsZero() && time.Since(ytDlpLastUpdate) < 10*time.Minute {
		done := make(chan struct{})
		close(done)
		return done
	}
	ytDlpLastUpdate = time.Now()
	done := make(chan struct{})
	ytDlpUpdating = done
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		err := exec.CommandContext(ctx, path, "-U", "--no-warnings").Run()
		if err == nil {
			// Record the check so an up-to-date binary isn't re-checked on
			// every launch. A failed attempt is left untouched and retried.
			now := time.Now()
			_ = os.Chtimes(path, now, now)
		}
		ytDlpUpdateMu.Lock()
		ytDlpUpdating = nil
		ytDlpUpdateMu.Unlock()
		close(done)
	}()
	return done
}

// updateYtDlp updates yt-dlp and waits for it, but never longer than maxWait
// or the caller's context.
func updateYtDlp(ctx context.Context, path string, maxWait time.Duration) {
	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case <-startYtDlpUpdate(path):
	case <-timer.C:
	case <-ctx.Done():
	}
}

// refreshStaleYtDlp updates a managed yt-dlp that has not been refreshed for
// ytDlpStaleAfter, waiting briefly so the very first track after a long gap
// already uses the new version.
func refreshStaleYtDlp(ctx context.Context, path string) {
	info, err := os.Stat(path)
	if err != nil || time.Since(info.ModTime()) < ytDlpStaleAfter {
		return
	}
	updateYtDlp(ctx, path, 30*time.Second)
}

// extractWithYtDlp asks yt-dlp for a direct audio URL plus metadata. On
// failure it returns nil and the last line yt-dlp printed to stderr.
func (a *YouTubeAdapter) extractWithYtDlp(ctx context.Context, ytDlpPath, id, videoURL string) (*Track, string) {
	// --print urls / duration / title / channel in one call.
	args := []string{
		"--print", "urls",
		"--print", "duration",
		"--print", "title",
		"--print", "channel",
		"-f", "ba[ext=m4a]/ba",
		"--no-warnings",
		"--socket-timeout", "10",
		"--retries", "2",
	}
	if jsRuntimes := detectJSRuntimes(); jsRuntimes != "" {
		args = append(args, "--js-runtimes", jsRuntimes)
	}
	args = append(args, videoURL)

	ytCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ytCtx, ytDlpPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	directURL := strings.TrimSpace(lines[0])
	if strings.Contains(directURL, "googlevideo.com") {
		dur := 0
		title := "YouTube Video"
		artist := ""
		if len(lines) >= 2 {
			fmt.Sscanf(strings.TrimSpace(lines[1]), "%d", &dur)
		}
		if len(lines) >= 3 && strings.TrimSpace(lines[2]) != "" {
			title = strings.TrimSpace(lines[2])
		}
		if len(lines) >= 4 && strings.TrimSpace(lines[3]) != "" {
			artist = strings.TrimSpace(lines[3])
		}
		return &Track{
			ID:           id,
			Source:       a.Name(),
			Title:        title,
			Artist:       artist,
			Duration:     dur,
			StreamURL:    directURL,
			License:      "CC",
			ThumbnailURL: "https://i.ytimg.com/vi/" + id + "/mqdefault.jpg",
		}, ""
	}

	tail := lastLine(stderr.String())
	if tail == "" && runErr != nil {
		tail = runErr.Error()
	}
	return nil, tail
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "\n"); i >= 0 {
		s = s[i+1:]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func resolveFailure(id, detail string) error {
	if detail != "" {
		return fmt.Errorf("youtube: failed to resolve audio stream URL for video %s: %s", id, detail)
	}
	return fmt.Errorf("youtube: failed to resolve audio stream URL for video %s", id)
}

// ─────────────────────────────────────────────────────────────────────────────
// Exported helpers used by `moodwave doctor` and the TUI start-up refresh.
// ─────────────────────────────────────────────────────────────────────────────

// FindYtDlp returns the yt-dlp executable the resolver will use (PATH first,
// then Moodwave's cache directory) and whether it is the copy Moodwave
// manages itself.
func FindYtDlp() (path string, managed bool, ok bool) {
	name := "yt-dlp"
	if runtime.GOOS == "windows" {
		name = "yt-dlp.exe"
	}
	if p, err := exec.LookPath(name); err == nil {
		return p, isManagedYtDlp(p), true
	}
	if cacheDir, err := os.UserCacheDir(); err == nil {
		p := filepath.Join(cacheDir, "moodwave", name)
		if _, err := os.Stat(p); err == nil {
			return p, true, true
		}
	}
	return "", false, false
}

// YtDlpVersion runs `yt-dlp --version` (e.g. "2026.12.12").
func YtDlpVersion(ctx context.Context, path string) (string, error) {
	vctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(vctx, path, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("yt-dlp --version: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// YtDlpAge returns how old a yt-dlp release is, from its date-based version
// string ("2026.07.04" or "2026.07.04.1"). ok is false for other formats
// (nightly/source builds), which are then treated as current.
func YtDlpAge(version string) (time.Duration, bool) {
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return 0, false
	}
	t, err := time.Parse("2006.01.02", strings.Join(parts[:3], "."))
	if err != nil {
		return 0, false
	}
	return time.Since(t), true
}

// YtDlpStale reports whether a yt-dlp version is older than the refresh
// threshold. YouTube changes often enough that old copies stop working.
func YtDlpStale(version string) bool {
	age, ok := YtDlpAge(version)
	return ok && age > ytDlpStaleAfter
}

// UpdateYtDlpNow runs `yt-dlp -U` synchronously and returns the version
// afterwards. Standalone builds (Moodwave's own copy, or a binary someone
// dropped on PATH) update in place; package-manager installs refuse, and the
// error then says which command to use instead.
func UpdateYtDlpNow(ctx context.Context, path string) (string, error) {
	uctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var stderr, stdout bytes.Buffer
	cmd := exec.CommandContext(uctx, path, "-U", "--no-warnings")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	out := stdout.String() + stderr.String()
	if runErr != nil || strings.Contains(strings.ToLower(out), "error") {
		hint := "update it with your package manager (pip install -U yt-dlp, brew upgrade yt-dlp, winget upgrade yt-dlp)"
		detail := lastLine(out)
		if detail == "" && runErr != nil {
			detail = runErr.Error()
		}
		return "", fmt.Errorf("%s — %s", detail, hint)
	}
	now := time.Now()
	_ = os.Chtimes(path, now, now)
	ytDlpUpdateMu.Lock()
	ytDlpLastUpdate = now
	ytDlpUpdateMu.Unlock()
	return YtDlpVersion(ctx, path)
}

// RefreshYtDlpInBackground starts a `yt-dlp -U` for Moodwave's own copy if it
// has not been refreshed recently, without waiting for it. Called when the
// TUI starts so the first song already uses a current yt-dlp.
func RefreshYtDlpInBackground() {
	path, managed, ok := FindYtDlp()
	if !ok || !managed {
		return
	}
	info, err := os.Stat(path)
	if err != nil || time.Since(info.ModTime()) < ytDlpStaleAfter {
		return
	}
	startYtDlpUpdate(path)
}
