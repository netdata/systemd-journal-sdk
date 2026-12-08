package journal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNetdataObservedTimePaging(t *testing.T) {
	const second uint64 = 1_755_000_000
	const end = (second+1)*1_000_000 - 1
	dir := t.TempDir()
	// The last matching record is committed minutes later in a separate file.
	// Only its source time tells us that the file overlaps the incident.
	files := [][]struct {
		name              string
		observed, journal uint64
	}{
		{{"previous", end - 1, end - 1}, {"a", end, end}},
		{{"b", end, end + 1}, {"outside", end + 1, end + 2}},
		{{"c", end, end + 240_000_000}},
	}
	for i, rows := range files {
		var entries []explorerTestEntry
		for _, row := range rows {
			entries = append(entries, explorerTestEntry{row.journal, [][]byte{[]byte("MESSAGE=" + row.name), []byte("SERVICE=resolver"), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", row.observed))}})
		}
		if err := os.Rename(createExplorerRawJournal(t, entries), filepath.Join(dir, fmt.Sprintf("part%d.journal", i))); err != nil {
			t.Fatal(err)
		}
	}
	base := SystemdJournalPluginCompatibleNetdataFunction()
	info, err := base.RunDirectoryRequestJSON(dir, map[string]any{"info": true})
	if err != nil {
		t.Fatal(err)
	}
	if got := responsePaginationColumn(info); got != "timestamp" {
		t.Fatalf("default pagination = %q", got)
	}
	fn := base.WithObservedTimePaging()
	query := func(params map[string]any) map[string]any {
		t.Helper()
		response, err := fn.RunDirectoryRequestJSON(dir, params)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	key := responsePaginationColumn(query(map[string]any{"info": true}))
	if key == "timestamp" {
		t.Fatal("observed times can tie and cannot serve as row keys")
	}
	point := query(map[string]any{"after": end, "before": end})
	assertStringSlice(t, responseColumnStrings(t, point, "MESSAGE"), []string{"c", "b", "a"})
	tail := query(map[string]any{"after": second, "before": second, "data_only": true, "tail": true, "anchor": end + 1, "if_modified_since": end + 1})
	assertStringSlice(t, responseColumnStrings(t, tail, "MESSAGE"), []string{"c"})
	for _, direction := range []string{"backward", "forward"} {
		assertObservedTimePageWalk(t, query, direction, key, second, end)
	}
}

func responsePaginationColumn(resp map[string]any) string {
	return resp["pagination"].(map[string]any)["column"].(string)
}

func assertObservedTimePageWalk(t *testing.T, query func(map[string]any) map[string]any, direction, key string, second, end uint64) {
	t.Helper()
	params := map[string]any{"after": second - 1, "before": second, "last": 2, "direction": direction, "histogram": "SERVICE", "facets": []any{"SERVICE"}}
	seen := map[string]int{}
	for page := 0; page < 4; page++ {
		resp := query(params)
		if page == 0 {
			if n := responseHistogramTotal(t, resp, "histogram", "resolver"); n != 4 {
				t.Fatalf("histogram = %d, want 4", n)
			}
			if n := responseFacetCount(t, resp, "facets", "SERVICE", "resolver"); n != 4 {
				t.Fatalf("facet = %d, want 4", n)
			}
		}
		if responsePaginationColumn(resp) != key {
			t.Fatal("query and info disagree on pagination")
		}
		names := responseColumnStrings(t, resp, "MESSAGE")
		if len(names) == 0 {
			break
		}
		times := responseColumnUint64s(t, resp, "timestamp")
		anchors := responseColumnUint64s(t, resp, key)
		for i, name := range names {
			seen[name]++
			want := end
			if name == "previous" {
				want--
			}
			if times[i] != want {
				t.Errorf("%s source time = %d, want %d", name, times[i], want)
			}
		}
		params["data_only"] = true
		if direction == "forward" {
			params["anchor"] = anchors[0]
		} else {
			params["anchor"] = anchors[len(anchors)-1]
		}
	}
	if len(seen) != 4 || seen["previous"] != 1 || seen["a"] != 1 || seen["b"] != 1 || seen["c"] != 1 {
		t.Errorf("%s pages returned %v", direction, seen)
	}
}

func TestNetdataObservedTimeCursorBelowBoundThreshold(t *testing.T) {
	const end = uint64(1_000_000_000_000)
	var entries []explorerTestEntry
	for stamp := end - 3; stamp <= end; stamp++ {
		entries = append(entries, explorerTestEntry{stamp, [][]byte{[]byte("MESSAGE=test")}})
	}
	dir := filepath.Dir(createExplorerRawJournal(t, entries))
	fn := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	older, newer := []uint64{end - 2, end - 3}, []uint64{end, end - 1}
	for _, tc := range []struct {
		direction   string
		anchorIndex int
		pages       [][]uint64
	}{
		{"backward", 1, [][]uint64{newer, older, nil}},
		{"forward", 0, [][]uint64{older, newer, nil}},
	} {
		t.Run(tc.direction, func(t *testing.T) {
			request := map[string]any{"before": end, "last": 2, "direction": tc.direction}
			for i, want := range tc.pages {
				response, err := fn.RunDirectoryRequestJSON(dir, request)
				if err != nil {
					t.Fatal(err)
				}
				cursors := responseColumnUint64s(t, response, responsePaginationColumn(response))
				if !slices.Equal(cursors, want) {
					t.Fatalf("page %d: cursors = %v, want %v", i+1, cursors, want)
				}
				if len(cursors) != 0 {
					request["anchor"] = cursors[tc.anchorIndex]
					request["data_only"] = true
				}
			}
		})
	}
}
