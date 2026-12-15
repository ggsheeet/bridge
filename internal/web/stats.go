package web

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
	_ "time/tzdata" // zone data, so a scratch image can resolve statsZone
)

// VisitsFile is the NDJSON file name under DATA_DIR.
const VisitsFile = "visits.ndjson"

// statsZone is the zone used to pick the calendar day for each visit.
const statsZone = "America/Mexico_City"

// RunStats implements `bridge stats [file]` and returns the process exit code.
// With no argument it reads DATA_DIR/visits.ndjson. It never starts the server.
func RunStats(args []string, stdout, stderr io.Writer, dataDir string) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "usage: bridge stats [file]")
		return 2
	}

	var path string
	switch {
	case len(args) == 1:
		path = args[0]
	case dataDir != "":
		path = filepath.Join(dataDir, VisitsFile)
	default:
		fmt.Fprintln(stderr, "stats: no file given and DATA_DIR is not set")
		return 2
	}

	loc, err := time.LoadLocation(statsZone)
	if err != nil {
		fmt.Fprintf(stderr, "stats: loading time zone %s: %v\n", statsZone, err)
		return 1
	}

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(stderr, "stats: cannot read %s: %v\n", path, err)
		return 1
	}
	defer f.Close()

	skipped, err := WriteStats(stdout, f, loc)
	if err != nil {
		fmt.Fprintf(stderr, "stats: reading %s: %v\n", path, err)
		return 1
	}
	if skipped > 0 {
		fmt.Fprintf(stderr, "stats: skipped %d malformed line(s)\n", skipped)
	}
	return 0
}

// WriteStats reads NDJSON visit events from r and writes counts per day, event,
// and via. Days are cut in loc. Lines that are not valid events are skipped,
// and the number skipped is returned.
func WriteStats(w io.Writer, r io.Reader, loc *time.Location) (int, error) {
	type key struct{ day, event, via string }
	counts := make(map[key]int)
	skipped := 0

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		var ev visitEvent
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			skipped++
			continue
		}
		t, err := time.Parse(time.RFC3339, ev.T)
		if err != nil {
			skipped++
			continue
		}
		counts[key{t.In(loc).Format("2006-01-02"), ev.E, ev.Via}]++
	}
	if err := sc.Err(); err != nil {
		return skipped, err
	}

	keys := make([]key, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.day != b.day {
			return a.day < b.day
		}
		if a.event != b.event {
			return a.event < b.event
		}
		return a.via < b.via
	})

	bw := bufio.NewWriter(w)
	fmt.Fprintln(bw, "day\tevent\tvia\tcount")
	for _, k := range keys {
		fmt.Fprintf(bw, "%s\t%s\t%s\t%d\n", k.day, k.event, k.via, counts[k])
	}
	return skipped, bw.Flush()
}
