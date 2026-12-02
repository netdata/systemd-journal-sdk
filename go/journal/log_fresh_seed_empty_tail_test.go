package journal

import (
	"path/filepath"
	"testing"
)

// An empty eager file has no tail realtime, so it must not replace the fresh
// realtime seed on the next open.
func TestFreshSeedSurvivesEmptyEagerFile(t *testing.T) {
	const seed = uint64(1_700_000_000_000_000)
	root := t.TempDir()
	config := LogConfig{
		Options:               testOptions(),
		Source:                "system",
		OpenMode:              LogOpenEager,
		FreshRealtimeSeedUsec: FreshRealtimeSeed(seed),
	}

	log, err := NewLog(root, config)
	if err != nil {
		t.Fatalf("NewLog(eager) error = %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close(eager) error = %v", err)
	}

	config.OpenMode = LogOpenLazy
	log, err = NewLog(root, config)
	if err != nil {
		t.Fatalf("NewLog(lazy) error = %v", err)
	}
	if err := log.Append(
		[]Field{StringField("MESSAGE", "below seed")},
		EntryOptions{RealtimeUsec: seed - 10, MonotonicUsec: 1},
	); err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close(lazy) error = %v", err)
	}

	reader, err := OpenDirectory(filepath.Join(root, config.Options.MachineID.String()))
	if err != nil {
		t.Fatalf("OpenDirectory() error = %v", err)
	}
	defer reader.Close()
	if err := reader.Next(); err != nil {
		t.Fatalf("Next() error = %v", err)
	}
	got, err := reader.GetRealtimeUsec()
	if err != nil {
		t.Fatalf("GetRealtimeUsec() error = %v", err)
	}
	if want := seed + 1; got != want {
		t.Fatalf("realtime = %d, want %d", got, want)
	}
}
