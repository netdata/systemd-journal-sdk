package journal

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestNetdataObservedTimeAnchoredAggregates(t *testing.T) {
	const start = uint64(1_755_000_000_000_000)
	const anchor = start + 2_000_000
	entries := []struct{ commit, observed uint64 }{
		{start + 100, start + 100},
		{start + 1_000_001, start + 100},
		{anchor, start + 300},
		{start + 3_000_000, start + 200},
		{start + 4_000_000, start + 1_000_000}, // Outside the incident.
	}
	var rows []explorerTestEntry
	for _, entry := range entries {
		rows = append(rows, explorerTestEntry{entry.commit, [][]byte{
			[]byte("SERVICE=test"),
			[]byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", entry.observed)),
		}})
	}
	dir := filepath.Dir(createExplorerRawJournal(t, rows))
	function := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	query := func(params map[string]any) map[string]any {
		t.Helper()
		params["after"], params["before"] = start, start+999_999
		params["histogram"], params["facets"] = "SERVICE", []any{"SERVICE"}
		response, err := function.RunDirectoryRequestJSON(dir, params)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	checkAnalysis := func(t *testing.T, response map[string]any, suffix string, want uint64) {
		t.Helper()
		if got := responseFacetCount(t, response, "facets"+suffix, "SERVICE", "test"); got != want {
			t.Errorf("facet count = %d, want %d", got, want)
		}
		if got := responseHistogramTotal(t, response, "histogram"+suffix, "test"); got != want {
			t.Errorf("histogram count = %d, want %d", got, want)
		}
	}
	full := query(map[string]any{})
	checkAnalysis(t, full, "", 4)
	key := full["pagination"].(map[string]any)["column"].(string)
	for _, page := range []struct {
		direction string
		cursors   []uint64
	}{
		{"backward", []uint64{entries[1].commit, entries[0].commit}},
		{"forward", []uint64{entries[3].commit}},
	} {
		t.Run(page.direction, func(t *testing.T) {
			params := map[string]any{"direction": page.direction, "anchor": anchor, "last": 2}
			response := query(params)
			checkAnalysis(t, response, "", 4)
			if got := responseColumnUint64s(t, response, key); !slices.Equal(got, page.cursors) {
				t.Errorf("full page cursors = %v, want %v", got, page.cursors)
			}
			if got := numericUint64(anyMap(t, response["items"])["matched"]); got != uint64(len(page.cursors)) {
				t.Errorf("items.matched = %d, want %d", got, len(page.cursors))
			}
			params["data_only"] = true
			response = query(params)
			if got := responseColumnUint64s(t, response, key); !slices.Equal(got, page.cursors) {
				t.Errorf("data-only page cursors = %v, want %v", got, page.cursors)
			}
			for _, name := range []string{"facets", "histogram", "items", "facets_delta", "histogram_delta", "items_delta"} {
				if _, exists := response[name]; exists {
					t.Errorf("data-only page includes %s", name)
				}
			}
			params["delta"] = true
			response = query(params)
			checkAnalysis(t, response, "_delta", uint64(len(page.cursors)))
			if got := responseColumnUint64s(t, response, key); !slices.Equal(got, page.cursors) {
				t.Errorf("delta page cursors = %v, want %v", got, page.cursors)
			}
		})
	}
	tail := query(map[string]any{
		"anchor": anchor, "if_modified_since": anchor, "tail": true, "data_only": true, "delta": true,
	})
	checkAnalysis(t, tail, "_delta", 1)
	if got := responseColumnUint64s(t, tail, key); !slices.Equal(got, []uint64{entries[3].commit}) {
		t.Errorf("tail cursors = %v, want [%d]", got, entries[3].commit)
	}
	if got := numericUint64(anyMap(t, tail["items_delta"])["matched"]); got != 1 {
		t.Errorf("items_delta.matched = %d, want 1", got)
	}
}

func TestNetdataObservedTimeDeltaBeyondPage(t *testing.T) {
	const start = uint64(1_755_000_000_000_000)
	stamp := func(index uint64) uint64 { return start + index*50_000 }
	var rows []explorerTestEntry
	for i := uint64(0); i <= 600; i++ {
		service := []string{"SERVICE=even", "SERVICE=odd"}[i%2]
		rows = append(rows, explorerTestEntry{stamp(i), [][]byte{
			[]byte(service), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", stamp(i)-10)),
		}})
	}
	dir := filepath.Dir(createExplorerRawJournal(t, rows))
	function := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	for _, tc := range []struct {
		name, direction   string
		anchor, even, odd uint64
		page              []uint64
	}{
		{"tail", "backward", 0, 300, 300, []uint64{stamp(600), stamp(599)}},
		{"forward", "forward", 101, 250, 249, []uint64{stamp(103), stamp(102)}},
		{"backward", "backward", 401, 200, 200, []uint64{stamp(400), stamp(399)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := map[string]any{
				"after": start + 1, "before": stamp(600), "last": 2, "direction": tc.direction,
				"anchor": stamp(tc.anchor), "data_only": true, "delta": true,
				"histogram": "SERVICE", "facets": []any{"SERVICE"},
			}
			if tc.name == "tail" {
				params["tail"], params["if_modified_since"] = true, start
			}
			response, err := function.RunDirectoryRequestJSON(dir, params)
			if err != nil {
				t.Fatal(err)
			}
			if numericUint64(response["status"]) != 200 || response["partial"] != false {
				t.Fatalf("status = %v, partial = %v", response["status"], response["partial"])
			}
			page := responseColumnUint64s(t, response, "journal_timestamp")
			if !slices.Equal(page, tc.page) {
				t.Fatalf("page cursors = %v, want %v", page, tc.page)
			}
			if got := numericUint64(anyMap(t, response["items_delta"])["matched"]); got != tc.even+tc.odd {
				t.Errorf("items_delta.matched = %d, want %d", got, tc.even+tc.odd)
			}
			for service, want := range map[string]uint64{"even": tc.even, "odd": tc.odd} {
				if got := responseFacetCount(t, response, "facets_delta", "SERVICE", service); got != want {
					t.Errorf("%s facet = %d, want %d", service, got, want)
				}
				if got := responseHistogramTotal(t, response, "histogram_delta", service); got != want {
					t.Errorf("%s histogram = %d, want %d", service, got, want)
				}
			}
			if tc.name == "tail" {
				if got := numericUint64(response["last_modified"]); got != stamp(600) {
					t.Fatalf("last_modified = %d, want %d", got, stamp(600))
				}
				params["anchor"], params["if_modified_since"] = page[0], response["last_modified"]
				next, err := function.RunDirectoryRequestJSON(dir, params)
				if err != nil {
					t.Fatal(err)
				}
				if got := numericUint64(next["status"]); got != 304 {
					t.Errorf("next poll status = %d, want 304", got)
				}
			}
		})
	}
}
