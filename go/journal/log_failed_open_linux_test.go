//go:build linux

package journal

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogFailedOpenReleasesWriter(t *testing.T) {
	root := t.TempDir()
	config := LogConfig{Options: testOptions(), Source: "system"}
	first := mustNewLogForTest(t, root, config, "seed archive")
	appendLogRange(t, first, "failed-open", "seed", 0, 1, 1_700_002_276_000_000)
	closeLogForTest(t, first, "seed archive")

	dir := filepath.Join(root, config.Options.MachineID.String())
	archives := journalFiles(t, dir)
	if len(archives) != 1 {
		t.Fatalf("seeded %d journal files, want one", len(archives))
	}
	original, err := os.ReadFile(archives[0])
	if err != nil {
		t.Fatal(err)
	}

	var activePath string
	var liveWriterChecked bool
	retentionErr := errors.New("synthetic retention accounting failure")
	config.OpenMode = LogOpenEager
	config.RetentionPolicy = RetentionPolicy{}.WithMaxBytes(1 << 30)
	config.Lifecycle = LogLifecycleObserverFunc(func(event LogLifecycleEvent) {
		if event.Type == LogLifecycleCreated {
			activePath = event.ActivePath
		}
	})
	config.ArtifactSizer = LogArtifactSizeFunc(func(path string) (uint64, error) {
		if path == activePath {
			fds, mapped := journalProcessResources(t, path)
			// Chain discovery can account for the file before reopening it.
			if fds > 0 && mapped {
				liveWriterChecked = true
				return 0, retentionErr
			}
		}
		return 0, nil
	})

	assertFailedOpen := func(mode LogOpenMode) {
		t.Helper()
		config.OpenMode = mode
		liveWriterChecked = false
		log, err := NewLog(root, config)
		if log != nil || !errors.Is(err, retentionErr) || !liveWriterChecked {
			t.Fatalf("NewLog(%d) = (%v, %v), want a retention error after acquiring the writer", mode, log, err)
		}
		if fds, mapped := journalProcessResources(t, activePath); fds != 0 || mapped {
			t.Fatalf("NewLog(%d) left active writer resources: descriptors=%d, mapped=%t", mode, fds, mapped)
		}
	}
	assertFailedOpen(LogOpenEager)

	// Model an interrupted writer with a committed entry. Startup discards an
	// empty active instead of attaching a writer to it.
	interrupted, err := OpenWithOptions(activePath, config.Options)
	if err != nil {
		t.Fatal(err)
	}
	entry := []Field{StringField("MESSAGE", "interrupted writer")}
	if err := interrupted.Append(entry, EntryOptions{RealtimeUsec: 1_700_002_276_000_001, MonotonicUsec: 2}); err != nil {
		t.Fatal(errors.Join(err, interrupted.release()))
	}
	if err := interrupted.release(); err != nil {
		t.Fatal(err)
	}
	assertFailedOpen(LogOpenLazy)

	current, err := os.ReadFile(archives[0])
	if err != nil || !bytes.Equal(current, original) {
		t.Fatalf("archived journal changed across failed opens: %v", err)
	}

	config.ArtifactSizer = nil
	retry := mustNewLogForTest(t, root, config, "retry after retention failure")
	if retry.ActivePath() != activePath {
		t.Fatalf("retry active path = %q, want %q", retry.ActivePath(), activePath)
	}
	appendLogRange(t, retry, "failed-open", "retry", 2, 3, 1_700_002_276_000_000)
	closeLogForTest(t, retry, "retry after retention failure")
	t.Run("journalctl", func(t *testing.T) {
		for _, path := range journalFiles(t, dir) {
			verifyJournalctl(t, path)
		}
	})
}

func journalProcessResources(t *testing.T, path string) (descriptors int, mapped bool) {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if target, _ := os.Readlink(filepath.Join("/proc/self/fd", entry.Name())); target == path {
			descriptors++
		}
	}
	maps, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(maps), "\n") {
		if strings.HasSuffix(line, " "+path) {
			return descriptors, true
		}
	}
	return descriptors, false
}
