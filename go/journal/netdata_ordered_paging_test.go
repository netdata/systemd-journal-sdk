package journal

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

func orderedPageRequest(last int) map[string]any {
	return map[string]any{
		"after": 1_700_000_000, "before": 1_700_000_300,
		"direction": "forward", "data_only": true, "last": last,
	}
}

func TestNetdataOrderedForwardPages(t *testing.T) {
	const second = uint64(1_000_000)
	dir := t.TempDir()
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a1.journal"), second, 2*second, 3*second)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a2.journal"), 100*second, 101*second, 102*second)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a3.journal"), 200*second, 201*second)
	// b sorts last by end time, but has two rows on the second page.
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 4*second, 50*second, 250*second)

	query := SystemdJournalPluginCompatibleNetdataFunction().WithOrderedJournalPaging()
	req := orderedPageRequest(3)
	for i, want := range [][]string{
		{"a1-3000000", "a1-2000000", "a1-1000000"},
		{"a2-100000000", "b-50000000", "b-4000000"},
		{"a3-200000000", "a2-102000000", "a2-101000000"},
		{"b-250000000", "a3-201000000"},
	} {
		page, err := query.RunDirectoryRequestJSON(dir, req)
		if err != nil {
			t.Fatal(err)
		}
		assertStringSlice(t, responseColumnStrings(t, page, "MESSAGE"), want)
		if i == 0 && numericUint64(anyMap(t, page["_journal_files"])["matched"]) != 1 {
			t.Errorf("first page should scan only a1")
		}
		req["anchor"] = responseColumnUint64s(t, page, "timestamp")[0]
	}
}

func TestNetdataOrderedForwardBoundary(t *testing.T) {
	dir := t.TempDir()
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a.journal"), 10, 20)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 30_000_000)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "c.journal"), 20, 21, 60_000_000)
	query := SystemdJournalPluginCompatibleNetdataFunction().WithOrderedJournalPaging()
	req := orderedPageRequest(2)
	req["selections"] = map[string]any{"MESSAGE": []any{"a-10", "a-20", "c-20", "c-21"}}
	page, err := query.RunDirectoryRequestJSON(dir, req)
	if err != nil {
		t.Fatal(err)
	}
	assertStringSlice(t, responseColumnStrings(t, page, "MESSAGE"), []string{"c-20", "a-20", "a-10"})
	at := rowPayloadsTestTime + 20
	assertUint64Slice(t, responseColumnUint64s(t, page, "timestamp"), []uint64{at, at, at - 10})
	// The exact filter also matches c-21, only one microsecond past the edge.
	if examined := page["_stats"].(map[string]any)["sdk_explorer"].(ExplorerStats).RowsExamined; examined != 3 {
		t.Errorf("examined %d rows, want 3", examined)
	}
	req["anchor"] = at
	next, err := query.RunDirectoryRequestJSON(dir, req)
	if err != nil {
		t.Fatal(err)
	}
	assertStringSlice(t, responseColumnStrings(t, next, "MESSAGE"), []string{"c-21"})
}

func TestNetdataOrderedForwardBatchStop(t *testing.T) {
	dir := t.TempDir()
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a.journal"), 100, 101, 102)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 115)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "c.journal"), 10, 11, 12, 20, 21, 22, 200)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "d.journal"), 12, 13, 250)

	req := orderedPageRequest(2)
	req["anchor"] = rowPayloadsTestTime + 10
	query := SystemdJournalPluginCompatibleNetdataFunction().WithOrderedJournalPaging()
	for _, filter := range []string{"", "-1"} {
		req["query"] = filter // "-1" matches the anchor and both batches, but misses 20..22.
		page, err := query.RunDirectoryRequestJSON(dir, req)
		if err != nil {
			t.Fatal(err)
		}
		assertStringSlice(t, responseColumnStrings(t, page, "MESSAGE"), []string{"d-12", "c-12", "c-11"})
		// Two rows in a, the anchor and two retained rows in c, then the tie in d.
		stats := page["_stats"].(map[string]any)["sdk_explorer"].(ExplorerStats)
		if stats.RowsExamined != 6 || page["partial"] != false {
			t.Errorf("filter %q: examined %d rows, partial %v, want 6 and false", filter, stats.RowsExamined, page["partial"])
		}
	}
}

func TestNetdataOrderedOtherQueries(t *testing.T) {
	dir := t.TempDir()
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a.journal"), 10, 20)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 30_000_000)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "c.journal"), 15, 60_000_000)
	base := SystemdJournalPluginCompatibleNetdataFunction()
	ordered := base.WithOrderedJournalPaging()
	for _, changes := range []map[string]any{
		{"data_only": false}, {"delta": true}, {"direction": "backward"},
		{"tail": true, "anchor": rowPayloadsTestTime + 10, "if_modified_since": uint64(1)},
	} {
		req := orderedPageRequest(2)
		for k, v := range changes {
			req[k] = v
		}
		want, err := base.RunDirectoryRequestJSON(dir, req)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ordered.RunDirectoryRequestJSON(dir, req)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"status", "data", "_journal_files", "items", "items_delta", "pagination"} {
			if !reflect.DeepEqual(got[key], want[key]) {
				t.Errorf("%v changed %s: got %v, want %v", changes, key, got[key], want[key])
			}
		}
	}
}

// Keep caller state installed, as in application logs handlers.
type orderedPageState struct{}

func (orderedPageState) FileMetadata(string) *NetdataJournalFileMetadata     { return nil }
func (orderedPageState) UpdateFileJournalVsRealtimeDeltaUsec(string, uint64) {}

// One earlier candidate, then entries beyond the first file's page edge.
func orderedOverlapTail(tail int) []uint64 {
	times := make([]uint64, tail+1)
	times[0] = 99_999_999
	for i := range tail {
		times[i+1] = 120_000_000 + uint64(i)
	}
	return times
}

// "-1" matches the earlier batch. The misses are inside the old page edge.
// The final entry places this file last in the traversal.
func orderedFullBatchTail(tail int) []uint64 {
	times := make([]uint64, 200+tail+1)
	for i := range 200 {
		times[i] = 10_000_000 + uint64(i)
	}
	for i := range tail {
		times[200+i] = 20_000_000 + uint64(i)
	}
	times[200+tail] = 200_000_000
	return times
}

func orderedOverlapFixture(t testing.TB, times []uint64) func(string) map[string]any {
	t.Helper()
	dir := t.TempDir()
	first := make([]uint64, 200)
	for i := range first {
		first[i] = 100_000_000 + uint64(i)
	}
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "row-a.journal"), first...)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "row-b.journal"), 115_000_000)
	opts := testOptions()
	opts.DataHashTableBuckets = len(times)
	writeRowPayloadsTestJournalWithOptions(t, filepath.Join(dir, "row-c.journal"), opts, times...)
	query := SystemdJournalPluginCompatibleNetdataFunction().WithOrderedJournalPaging()
	req := orderedPageRequest(200)
	options := DefaultNetdataFunctionRunOptions()
	options.State = orderedPageState{}
	return func(filter string) map[string]any {
		req["query"] = filter
		page, err := query.RunDirectoryRequestJSONWithOptions(dir, req, options)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
}

func checkOrderedOverlap(t testing.TB, page map[string]any, filter string) uint64 {
	t.Helper()
	first := rowPayloadsTestTime + 99_999_999
	switch filter {
	case "100000":
		first++
	case "-1":
		first = rowPayloadsTestTime + 10_000_000
	}
	times := responseColumnUint64s(t, page, "timestamp")
	if len(times) != 200 || page["partial"] != false {
		t.Fatalf("unexpected page for %q: %v", filter, times)
	}
	for i, at := range times {
		if at != first+uint64(199-i) {
			t.Fatalf("unexpected timestamp at row %d for %q: %d", i, filter, at)
		}
	}
	return page["_stats"].(map[string]any)["sdk_explorer"].(ExplorerStats).RowsExamined
}

func TestNetdataOrderedForwardScanBound(t *testing.T) {
	query := orderedOverlapFixture(t, orderedOverlapTail(512))
	for _, filter := range []string{"", "row", "100000"} {
		if got := checkOrderedOverlap(t, query(filter), filter); got != 201 {
			t.Errorf("examined %d rows for %q, want 200 plus the one overlapping row", got, filter)
		}
	}
	batch := orderedOverlapFixture(t, orderedFullBatchTail(512))
	page := batch("-1")
	if got := checkOrderedOverlap(t, page, "-1"); got != 400 {
		t.Errorf("examined %d rows, want two batches of 200", got)
	}
	stats := page["_stats"].(map[string]any)["sdk_explorer"].(ExplorerStats)
	if stats.FTSScans != 400 || stats.DataPayloadsLoaded != 400 {
		t.Errorf("got %d scans and %d payloads, want 400 each", stats.FTSScans, stats.DataPayloadsLoaded)
	}
}

func BenchmarkNetdataOrderedForwardOverlap(b *testing.B) {
	for _, tail := range []int{1000, 100_000} {
		query := orderedOverlapFixture(b, orderedOverlapTail(tail))
		batch := orderedOverlapFixture(b, orderedFullBatchTail(tail))
		for _, tc := range []struct {
			name, filter string
			run          func(string) map[string]any
		}{
			{"unfiltered", "", query}, {"all_hits", "row", query},
			{"no_tail_hits", "100000", query}, {"full_batch_before_misses", "-1", batch},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, tail), func(b *testing.B) {
				var page map[string]any
				for b.Loop() {
					page = tc.run(tc.filter)
				}
				examined := checkOrderedOverlap(b, page, tc.filter)
				b.ReportMetric(float64(examined), "rows/op")
			})
		}
	}
}
