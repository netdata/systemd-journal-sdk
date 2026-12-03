package journal

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

const (
	bootRecoverySeedRoot     = "JOURNAL_TEST_BOOT_SEED_ROOT"
	bootRecoverySeedOwner    = "JOURNAL_TEST_BOOT_SEED_OWNER"
	bootRecoveryRealtime     = 1_700_003_100_000_000
	bootRecoveryOldMonotonic = 86_400_000_000
)

func TestLogRecoveredActiveBootClock(t *testing.T) {
	bootA, bootB := UUID{0xa}, UUID{0xb}
	if dir := os.Getenv(bootRecoverySeedRoot); dir != "" {
		writeBootRecoverySeed(t, dir, bootA, os.Getenv(bootRecoverySeedOwner) == "true")
		os.Exit(0) // Simulate process exit without archiving the active file.
	}

	for _, mode := range []struct {
		name  string
		owner bool
	}{{"machine", false}, {"owner", true}} {
		t.Run(mode.name, func(t *testing.T) {
			dir := t.TempDir()
			machineDir := filepath.Join(dir, testMachineID.String())
			seqID := seedBootRecoveryProcess(t, dir, machineDir, mode.owner)
			appendBootRecoveryEntries(t, dir, bootRecoveryConfig(bootB, mode.owner), bootA)

			files := journalFiles(t, machineDir)
			if len(files) != 3 {
				t.Fatalf("journal file count = %d, want three after rotation and restart", len(files))
			}
			assertBootRecoveryRows(t, files, seqID, bootA, bootB)
			t.Run("stock journalctl", func(t *testing.T) {
				requireCompactJournalctl(t)
				for _, path := range files {
					verifyJournalctl(t, path)
				}
			})
		})
	}
}

func bootRecoveryConfig(boot UUID, owner bool) LogConfig {
	return LogConfig{
		Options: Options{MachineID: testMachineID, BootID: boot, Compact: true},
		Source:  "system", IdentityMode: LogIdentityStrict, OpenMode: LogOpenEager,
		RootRetention: owner, StrictSystemdNaming: owner,
		RotationPolicy: RotationPolicy{}.WithMaxEntries(3),
	}
}

func writeBootRecoverySeed(t *testing.T, dir string, boot UUID, owner bool) {
	t.Helper()
	log := mustNewLogForTest(t, dir, bootRecoveryConfig(boot, owner), "seed active")
	if err := log.Append([]Field{StringField("MESSAGE", "old boot")}, EntryOptions{
		RealtimeUsec: bootRecoveryRealtime, MonotonicUsec: bootRecoveryOldMonotonic,
	}); err != nil {
		t.Fatal(err)
	}
	syncLogForTest(t, log, "seed active")
}

func seedBootRecoveryProcess(t *testing.T, dir, machineDir string, owner bool) UUID {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLogRecoveredActiveBootClock$")
	cmd.Env = append(os.Environ(), bootRecoverySeedRoot+"="+dir, bootRecoverySeedOwner+"="+strconv.FormatBool(owner))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("seed active: %v\n%s", err, out)
	}
	files := journalFiles(t, machineDir)
	if len(files) != 1 {
		t.Fatalf("seed file count = %d, want one recovered active", len(files))
	}
	header, err := readJournalHeader(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return header.seqnumID
}

func appendBootRecoveryEntries(t *testing.T, dir string, config LogConfig, oldBoot UUID) {
	t.Helper()
	log := mustNewLogForTest(t, dir, config, "recover active")
	t.Cleanup(func() { _ = log.Close() })
	if boot := config.Options.BootID; log.BootID() != boot {
		t.Errorf("log default boot = %s, want %s", log.BootID(), boot)
	}
	if err := log.Append([]Field{StringField("MESSAGE", "explicit boot")}, EntryOptions{
		BootID: oldBoot, RealtimeUsec: bootRecoveryRealtime + 1, MonotonicUsec: 42, MonotonicUsecSet: true,
	}); err != nil {
		t.Fatal(err)
	}
	for i, entry := range []struct {
		boot      UUID
		monotonic uint64
	}{{UUID{}, 42}, {config.Options.BootID, 42}, {UUID{}, 0}} {
		if err := log.AppendRaw([][]byte{[]byte("MESSAGE=new write")}, EntryOptions{
			BootID: entry.boot, RealtimeUsec: bootRecoveryRealtime + uint64(i+2),
			MonotonicUsec: entry.monotonic, MonotonicUsecSet: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	closeLogForTest(t, log, "recover active")

	restarted := mustNewLogForTest(t, dir, config, "restart on same boot")
	t.Cleanup(func() { _ = restarted.Close() })
	if err := restarted.Append([]Field{StringField("MESSAGE", "same boot restart")}, EntryOptions{
		RealtimeUsec: bootRecoveryRealtime + 5, MonotonicUsecSet: true,
	}); err != nil {
		t.Fatal(err)
	}
	closeLogForTest(t, restarted, "restart on same boot")
}

func assertBootRecoveryRows(t *testing.T, paths []string, seqID, bootA, bootB UUID) {
	t.Helper()
	var rows []*Entry
	for _, path := range paths {
		rows = append(rows, readBootRecoveryRows(t, path, seqID)...)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seqnum < rows[j].Seqnum })

	want := []uint64{bootRecoveryOldMonotonic, bootRecoveryOldMonotonic + 1, 42, 43, 44, 45}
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
}

func readBootRecoveryRows(t *testing.T, path string, seqID UUID) []*Entry {
	t.Helper()
	if err := VerifyIndex(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	if reader.Header().SeqnumID() != seqID {
		t.Fatalf("sequence identity changed in %s", path)
	}
	var rows []*Entry
	for {
		err := reader.Next()
		if errors.Is(err, errEndOfEntries) {
			return rows
		}
		if err != nil {
			t.Fatal(err)
		}
		row, err := reader.GetEntry()
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
}
