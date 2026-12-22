// Package playback provides the audio playback controller.
//
// Design: The playback layer shells out to a platform-native audio backend
// (mpv, ffplay, afplay, or Windows PowerShell). This keeps the binary small,
// avoids C/CGo audio library complexity, and supports virtually any stream
// format the backend handles.
//
// The PlaybackController manages a single background process representing
// the current stream. State transitions (play/pause/stop/next) are explicit
// and safe to call from any goroutine.
package playback

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// State represents the current playback state.
type State int

const (
	StateIdle State = iota
	StatePlaying
	StatePaused
	StateStopped
	StateBuffering
	StateError
)

// String returns a display-friendly state name.
func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StatePlaying:
		return "playing"
	case StatePaused:
		return "paused"
	case StateStopped:
		return "stopped"
	case StateBuffering:
		return "buffering"
	case StateError:
		return "error"
	default:
		return "unknown"
	}
}

// Status is the current playback snapshot.
type Status struct {
	State     State
	StreamURL string
	Title     string
	Artist    string
	Backend   string
	StartedAt time.Time
	Error     string
}

// Controller manages audio playback via a subprocess backend.
type Controller struct {
	mu      sync.Mutex
	status  Status
	backend Backend
	cmd     *exec.Cmd
	cancel  context.CancelFunc
}

// NewController creates a playback controller.
// backendOverride may be empty for auto-detection.
func NewController(backendOverride string) (*Controller, error) {
	b, err := detectBackend(backendOverride)
	if err != nil {
		return nil, fmt.Errorf("playback: no audio backend found: %w", err)
	}
	c := &Controller{
		backend: b,
		status:  Status{State: StateIdle, Backend: b.Name()},
	}
	return c, nil
}

// Play starts playing the stream at the given URL.
// If something is already playing, it is stopped first.
func (c *Controller) Play(ctx context.Context, streamURL, title, artist string) error {
	return c.PlayAt(ctx, streamURL, title, artist, 0)
}

// PlayAt is Play starting startSec seconds into the stream (used for seeking).
func (c *Controller) PlayAt(ctx context.Context, streamURL, title, artist string, startSec float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Stop any current playback.
	c.stopLocked()

	// Start new playback.
	playCtx, cancel := context.WithCancel(ctx)
	stderrBuf := &tailBuffer{}
	cmd, err := c.backend.Start(playCtx, streamURL, startSec, stderrBuf)
	if err != nil {
		cancel()
		c.status = Status{
			State:   StateError,
			Error:   err.Error(),
			Backend: c.backend.Name(),
		}
		return fmt.Errorf("playback: start failed: %w", err)
	}

	c.cmd = cmd
	c.cancel = cancel
	c.status = Status{
		State:     StatePlaying,
		StreamURL: streamURL,
		Title:     title,
		Artist:    artist,
		Backend:   c.backend.Name(),
		StartedAt: time.Now(),
	}

	// Monitor the process in a goroutine.
	go func() {
		err := cmd.Wait()
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.status.State == StatePlaying {
			tail := strings.TrimSpace(stderrBuf.String())
			switch {
			case err != nil:
				c.status.State = StateError
				c.status.Error = fmt.Sprintf("%v: %s", err, tail)
			case strings.Contains(tail, streamErrorMarker):
				// The player exited cleanly only because our downloader
				// closed its input after a failure — that is an error,
				// not a finished track.
				c.status.State = StateError
				c.status.Error = tail
			default:
				c.status.State = StateStopped
			}
		}
	}()

	return nil
}

// Pause sends a pause signal to the backend (if supported).
// For subprocess-based backends without pause support, this is a no-op.
func (c *Controller) Pause() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status.State == StatePlaying {
		c.backend.Pause(c.cmd)
		c.status.State = StatePaused
	}
}

// Resume resumes a paused stream.
func (c *Controller) Resume() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status.State == StatePaused {
		c.backend.Resume(c.cmd)
		c.status.State = StatePlaying
	}
}

// Stop terminates playback and releases all resources.
func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
}

// stopLocked terminates the current subprocess. Must be called with c.mu held.
func (c *Controller) stopLocked() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
		c.cmd = nil
	}
	c.status.State = StateStopped
}

// Status returns the current playback status (safe for concurrent reads).
func (c *Controller) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status
}

// IsPlaying returns true if audio is currently playing.
func (c *Controller) IsPlaying() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status.State == StatePlaying
}

// BackendName returns the name of the detected audio backend.
func (c *Controller) BackendName() string {
	return c.backend.Name()
}

// ──────────────────────────────────────────────────────────────────────────────
// Backend interface
// ──────────────────────────────────────────────────────────────────────────────

// Backend is the interface for platform audio backends.
type Backend interface {
	Name() string
	// Start launches the backend with the given stream URL.
	// startSec is where to begin, in seconds (0 = from the start).
	Start(ctx context.Context, streamURL string, startSec float64, stderr io.Writer) (*exec.Cmd, error)
	// Pause sends a pause signal (best-effort).
	Pause(cmd *exec.Cmd)
	// Resume sends a resume signal (best-effort).
	Resume(cmd *exec.Cmd)
}

// detectBackend finds the best available audio backend.
func detectBackend(override string) (Backend, error) {
	candidates := backendsFor(runtime.GOOS, override)
	for _, b := range candidates {
		if b.Available() {
			return b, nil
		}
	}
	return nil, fmt.Errorf("none of %v found in PATH", backendNames(candidates))
}

// backendNames returns a slice of backend names for error messages.
func backendNames(bs []availableBackend) []string {
	names := make([]string, len(bs))
	for i, b := range bs {
		names[i] = b.Name()
	}
	return names
}

// availableBackend extends Backend with an availability check.
type availableBackend interface {
	Backend
	Available() bool
}

// backendsFor returns the ordered list of backends to try for this OS.
func backendsFor(goos, override string) []availableBackend {
	var all []availableBackend

	switch goos {
	case "darwin":
		// On macOS: prefer ffplay (handles streams + uses CoreAudio),
		// then mpv, then afplay (native CoreAudio with ffmpeg pipe for streams)
		all = []availableBackend{
			&ffplayBackend{},
			&mpvBackend{},
			&afplayBackend{},
		}
	case "windows":
		// On Windows: ffplay > mpv > powershell fallback
		all = []availableBackend{
			&ffplayBackend{},
			&mpvBackend{},
			&windowsMediaBackend{},
		}
	default:
		// On Linux: ffplay > mpv
		all = []availableBackend{
			&ffplayBackend{},
			&mpvBackend{},
		}
	}

	if override != "" {
		// If an override is set, try it first.
		for i, b := range all {
			if b.Name() == override {
				return append([]availableBackend{all[i]}, append(all[:i], all[i+1:]...)...)
			}
		}
	}

	return all
}

func findFFplay() string {
	execName := "ffplay"
	if runtime.GOOS == "windows" {
		execName = "ffplay.exe"
	}
	if p, err := exec.LookPath(execName); err == nil {
		return p
	}
	if cacheDir, err := os.UserCacheDir(); err == nil {
		p := filepath.Join(cacheDir, "moodwave", execName)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return execName
}

func findYtDlp() string {
	execName := "yt-dlp"
	if runtime.GOOS == "windows" {
		execName = "yt-dlp.exe"
	}
	if p, err := exec.LookPath(execName); err == nil {
		return p
	}
	if cacheDir, err := os.UserCacheDir(); err == nil {
		p := filepath.Join(cacheDir, "moodwave", execName)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return execName
}

func cacheDirBin() string {
	if cacheDir, err := os.UserCacheDir(); err == nil {
		return filepath.Join(cacheDir, "moodwave")
	}
	return ""
}

// ──────────────────────────────────────────────────────────────────────────────
// mpv backend
// ──────────────────────────────────────────────────────────────────────────────

type mpvBackend struct{}

func (b *mpvBackend) Name() string { return "mpv" }

func (b *mpvBackend) Available() bool {
	_, err := exec.LookPath("mpv")
	return err == nil
}

func (b *mpvBackend) Start(ctx context.Context, streamURL string, startSec float64, stderr io.Writer) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, "mpv",
		fmt.Sprintf("--start=%.1f", startSec),
		"--no-video",
		"--no-terminal",
		"--quiet",
		"--cache=yes",
		"--cache-secs=30",
		streamURL,
	)
	if binDir := cacheDirBin(); binDir != "" {
		pathKey := "PATH"
		if runtime.GOOS == "windows" {
			pathKey = "Path"
		}
		pathVal := os.Getenv(pathKey)
		cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%s%c%s", pathKey, binDir, os.PathListSeparator, pathVal))
	}
	cmd.Stdout = io.Discard
	cmd.Stderr = stderr
	return cmd, cmd.Start()
}

func (b *mpvBackend) Pause(cmd *exec.Cmd)  { pauseProcess(cmd) }
func (b *mpvBackend) Resume(cmd *exec.Cmd) { resumeProcess(cmd) }

// ──────────────────────────────────────────────────────────────────────────────
// ffplay backend
// ──────────────────────────────────────────────────────────────────────────────

type ffplayBackend struct{}

func (b *ffplayBackend) Name() string { return "ffplay" }

func (b *ffplayBackend) Available() bool {
	// Check system PATH first
	if _, err := exec.LookPath("ffplay"); err == nil {
		return true
	}
	// Check moodwave cache (platform-aware binary name)
	if cacheDir, err := os.UserCacheDir(); err == nil {
		execName := "ffplay"
		if runtime.GOOS == "windows" {
			execName = "ffplay.exe"
		}
		p := filepath.Join(cacheDir, "moodwave", execName)
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// streamErrorMarker prefixes lines streamURLToWriter writes to the backend's
// stderr buffer when the download itself failed. ffplay exits cleanly when its
// stdin closes, so without this marker a failed download looks exactly like a
// track that finished, and the player silently skips to the next song.
const streamErrorMarker = "moodwave-stream:"

// youtubeChunkSize is the Range window used for googlevideo URLs. YouTube
// throttles or rejects very large open-ended requests; yt-dlp avoids that
// with ~10 MB chunks and so do we.
const youtubeChunkSize = 9 << 20

func streamURLToWriter(ctx context.Context, streamURL string, w io.WriteCloser, isStatic bool, report io.Writer) {
	defer w.Close()

	fail := func(format string, a ...interface{}) {
		if report != nil {
			fmt.Fprintf(report, "%s %s\n", streamErrorMarker, fmt.Sprintf(format, a...))
		}
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	chunked := strings.Contains(streamURL, "googlevideo.com")
	downloaded := int64(0)
	total := int64(-1) // unknown until the first Content-Range
	failures := 0
	const maxFailures = 8

	for failures < maxFailures {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if chunked && total >= 0 && downloaded >= total {
			return // whole file delivered
		}

		req, err := http.NewRequestWithContext(ctx, "GET", streamURL, nil)
		if err != nil {
			return
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36")
		switch {
		case chunked:
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", downloaded, downloaded+youtubeChunkSize-1))
		case isStatic && downloaded > 0:
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", downloaded))
		}

		resp, err := client.Do(req)
		if err != nil {
			failures++
			time.Sleep(1 * time.Second)
			continue
		}

		if resp.StatusCode != 200 && resp.StatusCode != 206 {
			resp.Body.Close()
			if chunked && resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && downloaded > 0 {
				return // asked past the end of the file
			}
			if resp.StatusCode == 403 || resp.StatusCode == 404 || resp.StatusCode == 410 {
				// Expired signature / forbidden: retrying the same URL is
				// pointless. Tell the controller so the track is re-resolved.
				fail("HTTP %d from stream server (link expired or blocked)", resp.StatusCode)
				return
			}
			failures++
			time.Sleep(1 * time.Second)
			continue
		}

		if chunked {
			// Content-Range: bytes 0-9437183/4123456
			if cr := resp.Header.Get("Content-Range"); cr != "" {
				if i := strings.LastIndex(cr, "/"); i >= 0 {
					var t int64
					if _, err := fmt.Sscanf(cr[i+1:], "%d", &t); err == nil {
						total = t
					}
				}
			} else if resp.StatusCode == 200 {
				// Server ignored Range and is sending the whole file.
				chunked = false
				if downloaded > 0 {
					resp.Body.Close()
					fail("server does not support resuming")
					return
				}
			}
		}

		buf := make([]byte, 32*1024)
		readOK := true
		for {
			select {
			case <-ctx.Done():
				resp.Body.Close()
				return
			default:
			}

			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				writeN, writeErr := w.Write(buf[:n])
				if writeN > 0 {
					downloaded += int64(writeN)
				}
				if writeErr != nil {
					resp.Body.Close()
					return // player closed its end (stopped/skipped)
				}
			}
			if readErr != nil {
				resp.Body.Close()
				if readErr == io.EOF {
					break
				}
				readOK = false // network/read error, reconnect
				break
			}
		}

		if readOK {
			if chunked {
				if total < 0 {
					return // no length info: nothing more to ask for
				}
				continue // next chunk, no delay
			}
			return
		}
		failures++
		time.Sleep(500 * time.Millisecond)
	}
	fail("download kept failing; giving up")
}

func (b *ffplayBackend) Start(ctx context.Context, streamURL string, startSec float64, stderr io.Writer) (*exec.Cmd, error) {
	ffplayPath := findFFplay()
	isStatic := strings.Contains(streamURL, "googlevideo.com") || strings.Contains(streamURL, "jamendo.com") || strings.Contains(streamURL, "storage.jamendo.com")

	// For static/signed URLs (YouTube, Jamendo), pipe through our HTTP streamer
	// to handle auth headers, retries, and resume properly
	// -ss makes ffplay skip to that position. On a piped (stdin) stream it
	// reads and discards up to it, which is quick for audio-only m4a.
	seek := []string{}
	if startSec > 0.5 {
		seek = []string{"-ss", fmt.Sprintf("%.1f", startSec)}
	}

	if isStatic {
		args := append(append([]string{}, seek...),
			"-nodisp",
			"-autoexit",
			"-infbuf",
			"-loglevel", "quiet",
		)
		// On macOS, force CoreAudio output for spatial audio support
		if runtime.GOOS == "darwin" {
			args = append(args, "-audio_buffer_size", "4096")
		}
		args = append(args, "-") // read from stdin

		ffplayCmd := exec.CommandContext(ctx, ffplayPath, args...)

		pipe, err := ffplayCmd.StdinPipe()
		if err != nil {
			return nil, err
		}

		ffplayCmd.Stdout = io.Discard
		ffplayCmd.Stderr = stderr

		if err := ffplayCmd.Start(); err != nil {
			return nil, fmt.Errorf("failed to start ffplay: %w", err)
		}

		go streamURLToWriter(ctx, streamURL, pipe, isStatic, stderr)

		return ffplayCmd, nil
	}

	// For non-static URLs (radio streams, etc.), use ffplay's built-in HTTP with reconnect
	args := append(append([]string{}, seek...),
		"-nodisp",
		"-autoexit",
		"-infbuf",
		"-loglevel", "quiet",
		"-reconnect", "1",
		"-reconnect_at_eof", "1",
		"-reconnect_streamed", "1",
		"-reconnect_delay_max", "5",
		"-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
	)
	if runtime.GOOS == "darwin" {
		args = append(args, "-audio_buffer_size", "4096")
	}
	args = append(args, streamURL)

	cmd := exec.CommandContext(ctx, ffplayPath, args...)
	cmd.Stdout = io.Discard
	cmd.Stderr = stderr
	return cmd, cmd.Start()
}

func (b *ffplayBackend) Pause(cmd *exec.Cmd)  { pauseProcess(cmd) }
func (b *ffplayBackend) Resume(cmd *exec.Cmd) { resumeProcess(cmd) }

// ──────────────────────────────────────────────────────────────────────────────
// afplay backend (macOS) — uses CoreAudio for native spatial audio support
// Only works with local files; for streaming URLs, ffplay/mpv are used instead.
// ──────────────────────────────────────────────────────────────────────────────

type afplayBackend struct{}

func (b *afplayBackend) Name() string { return "afplay" }

func (b *afplayBackend) Available() bool {
	_, err := exec.LookPath("afplay")
	return err == nil
}

func (b *afplayBackend) Start(ctx context.Context, streamURL string, startSec float64, stderr io.Writer) (*exec.Cmd, error) {
	// afplay only handles local files — for HTTP streams, we pipe through ffmpeg → afplay
	// ffmpeg decodes the stream, afplay plays raw PCM through CoreAudio (spatial audio support)
	isStream := strings.HasPrefix(streamURL, "http://") || strings.HasPrefix(streamURL, "https://")

	if isStream {
		// Use ffmpeg to decode the network stream to PCM, pipe to afplay for native CoreAudio output
		// This gives us: network streaming + CoreAudio spatial audio + proper format handling
		ffmpegPath := "ffmpeg"
		if cacheDir, err := os.UserCacheDir(); err == nil {
			cached := filepath.Join(cacheDir, "moodwave", "ffmpeg")
			if _, err := os.Stat(cached); err == nil {
				ffmpegPath = cached
			}
		}

		// ffmpeg decodes to WAV on stdout → afplay reads stdin
		cmd := exec.CommandContext(ctx, ffmpegPath,
			"-hide_banner",
			"-loglevel", "quiet",
			"-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			"-reconnect", "1",
			"-reconnect_at_eof", "1",
			"-reconnect_streamed", "1",
			"-ss", fmt.Sprintf("%.1f", startSec),
			"-i", streamURL,
			"-f", "s16le",    // raw PCM
			"-acodec", "pcm_s16le",
			"-ar", "44100",   // 44.1kHz
			"-ac", "2",       // stereo
			"pipe:1",         // output to stdout
		)
		cmd.Stderr = stderr

		// Pipe ffmpeg stdout → afplay stdin
		afplayCmd := exec.CommandContext(ctx, "afplay",
			"-f", "LEI16",    // little-endian signed 16-bit
			"-r", "44100",    // 44.1kHz
			"-c", "2",        // stereo
			"-",              // read from stdin
		)

		pipe, err := cmd.StdoutPipe()
		if err != nil {
			// Fallback: if pipe setup fails, try direct URL (will likely fail for HTTP)
			fallback := exec.CommandContext(ctx, "afplay", streamURL)
			fallback.Stderr = stderr
			return fallback, fallback.Start()
		}

		afplayCmd.Stdin = pipe
		afplayCmd.Stdout = io.Discard
		afplayCmd.Stderr = stderr

		// Start ffmpeg first, then afplay
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("failed to start ffmpeg for afplay pipe: %w", err)
		}
		if err := afplayCmd.Start(); err != nil {
			cmd.Process.Kill()
			return nil, fmt.Errorf("failed to start afplay: %w", err)
		}

		// Return afplay cmd for process management (killing afplay stops playback)
		// Also set up cleanup for ffmpeg when afplay exits
		go func() {
			_ = afplayCmd.Wait()
			_ = cmd.Process.Kill()
		}()

		return afplayCmd, nil
	}

	// Local files play directly through CoreAudio (full spatial audio, Atmos, etc.)
	cmd := exec.CommandContext(ctx, "afplay", streamURL)
	cmd.Stdout = io.Discard
	cmd.Stderr = stderr
	return cmd, cmd.Start()
}

func (b *afplayBackend) Pause(cmd *exec.Cmd)  { pauseProcess(cmd) }
func (b *afplayBackend) Resume(cmd *exec.Cmd) { resumeProcess(cmd) }

// ──────────────────────────────────────────────────────────────────────────────
// Windows PowerShell Media.SoundPlayer backend
// ──────────────────────────────────────────────────────────────────────────────

type windowsMediaBackend struct{}

func (b *windowsMediaBackend) Name() string { return "powershell" }

func (b *windowsMediaBackend) Available() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	_, err := exec.LookPath("powershell")
	return err == nil
}

func (b *windowsMediaBackend) Start(ctx context.Context, streamURL string, startSec float64, stderr io.Writer) (*exec.Cmd, error) {
	// Use PowerShell with WPF dispatcher pump for network audio streaming
	psScript := fmt.Sprintf(`
[System.Reflection.Assembly]::LoadWithPartialName('PresentationCore') | Out-Null
$synth = New-Object System.Windows.Media.MediaPlayer
$synth.Open([System.Uri]::new('%s'))
Start-Sleep -Milliseconds 2000
$synth.Play()
$synth.Position = [TimeSpan]::FromSeconds(%.1f)
Register-ObjectEvent $synth MediaFailed -Action { Write-Error $EventArgs.ErrorException.Message; exit 1 } | Out-Null
while ($synth.Position -lt $synth.NaturalDuration.TimeSpan -or $synth.NaturalDuration.HasTimeSpan -eq $false) {
    Start-Sleep -Milliseconds 500
    [System.Windows.Threading.Dispatcher]::CurrentDispatcher.Invoke([System.Windows.Threading.DispatcherPriority]::Background, [System.Action]{})
}
`, strings.ReplaceAll(streamURL, "'", "''"), startSec)

	cmd := exec.CommandContext(ctx, "powershell",
		"-NonInteractive",
		"-NoProfile",
		"-STA",
		"-Command", "-",
	)
	cmd.Stdin = strings.NewReader(psScript)
	cmd.Stdout = io.Discard
	cmd.Stderr = stderr
	return cmd, cmd.Start()
}

func (b *windowsMediaBackend) Pause(cmd *exec.Cmd)  { pauseProcess(cmd) }
func (b *windowsMediaBackend) Resume(cmd *exec.Cmd) { resumeProcess(cmd) }

// NoopController is a playback controller that does nothing.
// Used when no audio backend is available — allows the CLI to work in
// recommendations-only mode.
type NoopController struct {
	mu     sync.Mutex
	status Status
}

// NewNoopController creates a no-op playback controller.
func NewNoopController() *NoopController {
	return &NoopController{
		status: Status{State: StateIdle, Backend: "none"},
	}
}

func (c *NoopController) Play(_ context.Context, streamURL, title, artist string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status = Status{
		State:     StatePlaying, // show as "playing" for UX, even though no audio
		StreamURL: streamURL,
		Title:     title,
		Artist:    artist,
		Backend:   "none (no audio backend)",
		StartedAt: time.Now(),
	}
	return nil
}

func (c *NoopController) Pause() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status.State = StatePaused
}

func (c *NoopController) Resume() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status.State = StatePlaying
}

func (c *NoopController) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status.State = StateStopped
}

func (c *NoopController) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status
}

func (c *NoopController) IsPlaying() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status.State == StatePlaying
}

func (c *NoopController) BackendName() string {
	return "none"
}

type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

func (tb *tailBuffer) Write(p []byte) (n int, err error) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.data = append(tb.data, p...)
	if len(tb.data) > 4096 {
		tb.data = tb.data[len(tb.data)-4096:]
	}
	return len(p), nil
}

func (tb *tailBuffer) String() string {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return string(tb.data)
}
