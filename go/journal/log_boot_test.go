package journal

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

func TestLogRecoveredActiveBootClock(t *testing.T) {
	bootA, bootB := UUID{0xa}, UUID{0xb}
	const seedRoot = "JOURNAL_TEST_BOOT_SEED_ROOT"
	const seedOwner = "JOURNAL_TEST_BOOT_SEED_OWNER"
	config := func(boot UUID, owner bool) LogConfig {
		return LogConfig{
			Options: Options{MachineID: testMachineID, BootID: boot, Compact: true},
			Source:  "system", IdentityMode: LogIdentityStrict, OpenMode: LogOpenEager,
			RootRetention: owner, StrictSystemdNaming: owner,
			RotationPolicy: RotationPolicy{}.WithMaxEntries(3),
		}
	}
	const realtime = 1_700_003_100_000_000
	if dir := os.Getenv(seedRoot); dir != "" {
		log, err := NewLog(dir, config(bootA, os.Getenv(seedOwner) == "true"))
		if err != nil {
			t.Fatal(err)
		}
		if err := log.Append([]Field{StringField("MESSAGE", "old boot")}, EntryOptions{
			RealtimeUsec: realtime, MonotonicUsec: 86_400_000_000,
		}); err != nil {
			t.Fatal(err)
		}
		if err := log.Sync(); err != nil {
			t.Fatal(err)
		}
		os.Exit(0) // Simulate process exit without archiving the active file.
	}

	for _, mode := range []struct {
		name  string
		owner string
	}{{"machine", "false"}, {"owner", "true"}} {
		t.Run(mode.name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(os.Args[0], "-test.run=^TestLogRecoveredActiveBootClock$")
			cmd.Env = append(os.Environ(), seedRoot+"="+dir, seedOwner+"="+mode.owner)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("seed active: %v\n%s", err, out)
			}
			machineDir := filepath.Join(dir, testMachineID.String())
			seed := journalFiles(t, machineDir)
			if len(seed) != 1 {
				t.Fatalf("seed file count = %d, want one recovered active", len(seed))
			}
			header, err := readJournalHeader(seed[0])
			if err != nil {
				t.Fatal(err)
			}
			log, err := NewLog(dir, config(bootB, mode.owner == "true"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = log.Close() })
			if log.BootID() != bootB {
				t.Errorf("log default boot = %s, want %s", log.BootID(), bootB)
			}
			seqID := header.seqnumID
			for i, entry := range []struct {
				boot      UUID
				monotonic uint64
			}{{bootA, 42}, {UUID{}, 42}, {bootB, 42}, {UUID{}, 0}} {
				opts := EntryOptions{
					RealtimeUsec: realtime + uint64(i+1), BootID: entry.boot,
					MonotonicUsec: entry.monotonic, MonotonicUsecSet: true,
				}
				var err error
				if i == 0 {
					err = log.Append([]Field{StringField("MESSAGE", "explicit boot")}, opts)
				} else {
					err = log.AppendRaw([][]byte{[]byte("MESSAGE=new write")}, opts)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			restarted, err := NewLog(dir, config(bootB, mode.owner == "true"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = restarted.Close() })
			if err := restarted.Append([]Field{StringField("MESSAGE", "same boot restart")}, EntryOptions{
				RealtimeUsec: realtime + 5, MonotonicUsecSet: true,
			}); err != nil {
				t.Fatal(err)
			}
			if err := restarted.Close(); err != nil {
				t.Fatal(err)
			}

			var rows []*Entry
			files := journalFiles(t, machineDir)
			if len(files) != 3 {
				t.Fatalf("journal file count = %d, want three after rotation and restart", len(files))
			}
			_, stockJournalctl := exec.LookPath("journalctl")
			for _, path := range files {
				if stockJournalctl == nil {
					verifyJournalctl(t, path)
				}
				if err := VerifyIndex(t.Context(), path); err != nil {
					t.Fatal(err)
				}
				f, err := OpenFile(path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = f.Close() })
				if f.Header().SeqnumID() != seqID {
					t.Fatalf("sequence identity changed in %s", path)
				}
				for {
					if err := f.Next(); errors.Is(err, errEndOfEntries) {
						break
					} else if err != nil {
						t.Fatal(err)
					}
					row, err := f.GetEntry()
					if err != nil {
						t.Fatal(err)
					}
					rows = append(rows, row)
				}
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].Seqnum < rows[j].Seqnum })
			want := []uint64{86_400_000_000, 86_400_000_001, 42, 43, 44, 45}
			if len(rows) != len(want) {
				t.Fatalf("read %d entries, want %d", len(rows), len(want))
			}
			for i, row := range rows {
				boot := bootB
				if i < 2 {
					boot = bootA
				}
				if row.Seqnum != uint64(i+1) || row.BootID != boot ||
					row.Monotonic != want[i] || string(row.Fields["_BOOT_ID"]) != boot.String() {
					t.Errorf("entry %d got seq=%d boot=%s monotonic=%d field=%q, want seq=%d boot=%s monotonic=%d",
						i, row.Seqnum, row.BootID, row.Monotonic, row.Fields["_BOOT_ID"], i+1, boot, want[i])
				}
			}
		})
	}
}
