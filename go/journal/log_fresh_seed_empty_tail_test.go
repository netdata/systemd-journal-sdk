package journal

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	paths, err := filepath.Glob(filepath.Join(root, config.Options.MachineID.String(), "*.journal"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("journal files after eager close = %v, %v; want one", paths, err)
	}
	if header, err := readJournalHeader(paths[0]); err != nil || header.nEntries != 0 {
		t.Fatalf("eager file entries = %d, %v; want an empty file", header.nEntries, err)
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

// A journald-rotated empty file copies the previous tail seqnum but has zero
// clocks. Chain startup keeps sequence identity from it but takes the clock
// floor from the newest file with entries, on a seqnum tie or when the empty
// file is newer.
func TestChainClockComesFromFileWithEntries(t *testing.T) {
	const realtime = uint64(1_700_000_000_000_000)
	for _, bump := range []uint64{0, 1} {
		t.Run(fmt.Sprintf("bump=%d", bump), func(t *testing.T) {
			root := t.TempDir()
			config := LogConfig{Options: testOptions(), Source: "system"}
			log, err := NewLog(root, config)
			if err != nil {
				t.Fatal(err)
			}
			if err := log.Append([]Field{StringField("MESSAGE", "tail")},
				EntryOptions{RealtimeUsec: realtime, MonotonicUsec: 5}); err != nil {
				t.Fatal(err)
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			machineDir := filepath.Join(root, config.Options.MachineID.String())
			paths, err := filepath.Glob(filepath.Join(machineDir, "*.journal"))
			if err != nil || len(paths) != 1 {
				t.Fatalf("journal files = %v, %v", paths, err)
			}
			data, err := os.ReadFile(paths[0])
			if err != nil {
				t.Fatal(err)
			}
			tailSeqnum := binary.LittleEndian.Uint64(data[160:168])
			empty := append([]byte(nil), data...)
			binary.LittleEndian.PutUint64(empty[152:160], 0)               // n_entries
			binary.LittleEndian.PutUint64(empty[160:168], tailSeqnum+bump) // tail seqnum
			for _, at := range []int{168, 176, 184, 192, 200} {
				binary.LittleEndian.PutUint64(empty[at:at+8], 0)
			}
			copy(empty[56:72], make([]byte, 16)) // tail boot ID
			seqnumID, err := readJournalHeader(paths[0])
			if err != nil {
				t.Fatal(err)
			}
			name := fmt.Sprintf("system@%s-%016x-%016x.journal", seqnumID.seqnumID.String(), 0, 0)
			if err := os.WriteFile(filepath.Join(machineDir, name), empty, 0o644); err != nil {
				t.Fatal(err)
			}

			log, err = NewLog(root, config)
			if err != nil {
				t.Fatal(err)
			}
			if err := log.Append([]Field{StringField("MESSAGE", "below tail")},
				EntryOptions{RealtimeUsec: realtime - 10, MonotonicUsec: 1}); err != nil {
				t.Fatal(err)
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			got, cursor := readNewestRow(t, machineDir)
			wantSeqnum := fmt.Sprintf(";i=%x;", tailSeqnum+bump+1)
			if got != realtime+1 || !strings.Contains(cursor, wantSeqnum) {
				t.Fatalf("new row realtime=%d cursor=%s; want %d and %s", got, cursor, realtime+1, wantSeqnum)
			}
		})
	}
}

// readNewestRow returns the realtime and cursor of the newest row in dir.
func readNewestRow(t *testing.T, dir string) (uint64, string) {
	t.Helper()
	reader, err := OpenDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := reader.SeekTail(); err != nil {
		t.Fatal(err)
	}
	if ok, err := reader.StepBack(); !ok || err != nil {
		t.Fatalf("previous=%v,%v", ok, err)
	}
	realtime, err := reader.GetRealtimeUsec()
	if err != nil {
		t.Fatal(err)
	}
	cursor, err := reader.GetCursor()
	if err != nil {
		t.Fatal(err)
	}
	return realtime, cursor
}
