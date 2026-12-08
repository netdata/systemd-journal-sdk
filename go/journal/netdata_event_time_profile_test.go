package journal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type observedDisplayProfile struct {
	SystemdJournalProfile
}

func (observedDisplayProfile) RowOptions(map[string][][]byte) any { return "custom display" }

func TestNetdataObservedPagingSurvivesProfileReplacement(t *testing.T) {
	const usec = uint64(1755000000999999)
	dir := t.TempDir()
	write := []explorerTestEntry{
		{usec, [][]byte{[]byte("MESSAGE=first"), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", usec))}},
		{usec + 1, [][]byte{[]byte("MESSAGE=second"), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", usec))}},
	}
	if err := os.Rename(createExplorerRawJournal(t, write), filepath.Join(dir, "test.journal")); err != nil {
		t.Fatal(err)
	}
	base := SystemdJournalPluginCompatibleNetdataFunction()
	query := base.WithObservedTimePaging()
	query.Profile = observedDisplayProfile{}
	reply, err := query.RunDirectoryRequestJSON(dir, map[string]any{"after": usec, "before": usec})
	if err != nil {
		t.Fatal(err)
	}
	if got := reply["pagination"].(map[string]any)["column"]; got != "journal_timestamp" {
		t.Fatalf("pagination after display profile replacement = %v", got)
	}
	assertStringSlice(t, responseColumnStrings(t, reply, "MESSAGE"), []string{"second", "first"})
	assertStringSlice(t, responseColumnStrings(t, reply, "rowOptions"), []string{"custom display", "custom display"})
}

func TestNetdataObservedPagingNormalizesMissingTimeBounds(t *testing.T) {
	dir := t.TempDir()
	fn := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	for _, request := range []map[string]any{{}, {"after": -60}, {"before": -2}, {"after": -60, "before": -2}} {
		reply, err := fn.RunDirectoryRequestJSON(dir, request)
		if err != nil {
			t.Fatal(err)
		}
		echo := reply["_request"].(map[string]any)
		after, lower := echo["after_usec"].(uint64)
		before, upper := echo["before_usec"].(uint64)
		if !lower || !upper || after >= before {
			t.Fatalf("input %v normalized to [%v,%v]", request, echo["after_usec"], echo["before_usec"])
		}
	}
}

func TestNetdataObservedPagingOneSidedMicroseconds(t *testing.T) {
	const cutoff = uint64(1_720_000_000_500_000)
	const earliest = cutoff - 600_000_000 + 1 // First microsecond of the default 600-second window.
	future := uint64(time.Now().Add(24 * time.Hour).UnixMicro())
	var entries []explorerTestEntry
	for _, observed := range []uint64{earliest - 1, earliest, cutoff - 1, cutoff, cutoff + 1, future} {
		entries = append(entries, explorerTestEntry{observed + 10, [][]byte{
			[]byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", observed)),
		}})
	}
	dir := filepath.Dir(createExplorerRawJournal(t, entries))
	fn := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	for _, tc := range []struct {
		name    string
		request map[string]any
		want    []uint64
	}{
		{"after", map[string]any{"after": cutoff}, []uint64{cutoff + 1, cutoff}},
		{"after-zero-before", map[string]any{"after": cutoff, "before": 0}, []uint64{cutoff + 1, cutoff}},
		{"before", map[string]any{"before": cutoff}, []uint64{cutoff, cutoff - 1, earliest}},
		{"zero-after-before", map[string]any{"after": 0, "before": cutoff}, []uint64{cutoff, cutoff - 1, earliest}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := fn.RunDirectoryRequestJSON(dir, tc.request)
			if err != nil {
				t.Fatal(err)
			}
			if got := responseColumnUint64s(t, reply, "timestamp"); !slices.Equal(got, tc.want) {
				t.Errorf("observed times = %v, want %v", got, tc.want)
			}
		})
	}
}
