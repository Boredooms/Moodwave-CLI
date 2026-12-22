package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/moodwave/moodwave/internal/config"
	"github.com/moodwave/moodwave/internal/sources"
	"github.com/moodwave/moodwave/internal/updater"
)

func TestYtDlpAge(t *testing.T) {
	recent := time.Now().AddDate(0, 0, -3).Format("2006.01.02")
	old := time.Now().AddDate(0, -6, 0).Format("2006.01.02")
	cases := []struct {
		version string
		stale   bool
	}{
		{recent, false},
		{recent + ".1", false},
		{old, true},
		{old + ".2", true},
		{"nightly-build", false}, // unknown formats are treated as current
		{"", false},
	}
	for _, c := range cases {
		if got := sources.YtDlpStale(c.version); got != c.stale {
			t.Errorf("YtDlpStale(%q) = %v, want %v", c.version, got, c.stale)
		}
	}
	if age, ok := sources.YtDlpAge(old); !ok || age < 150*24*time.Hour {
		t.Errorf("YtDlpAge(%q) = %v, %v", old, age, ok)
	}
}

func TestAutoUpdateAllowed(t *testing.T) {
	saved := config.Version
	defer func() { config.Version = saved }()
	for _, c := range []struct {
		version string
		enabled bool
		want    bool
	}{
		{"2.1.0", true, true},
		{"v2.1.0", true, true},
		{"2.1.0", false, false}, // disabled in config
		{"dev", true, false},    // source builds never replace themselves
		{"0.0.0", true, false},
		{"", true, false},
	} {
		config.Version = c.version
		if got := updater.AutoUpdateAllowed(c.enabled); got != c.want {
			t.Errorf("AutoUpdateAllowed(version=%q, enabled=%v) = %v, want %v", c.version, c.enabled, got, c.want)
		}
	}
}

func TestDefaultConfigEnablesAutoUpdate(t *testing.T) {
	if !config.Defaults().AutoUpdate {
		t.Fatal("auto_update should default to true")
	}
	t.Setenv("MOODWAVE_NO_AUTO_UPDATE", "1")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AutoUpdate {
		t.Fatal("MOODWAVE_NO_AUTO_UPDATE=1 should disable auto-update")
	}
	_ = fmt.Sprint()
}
