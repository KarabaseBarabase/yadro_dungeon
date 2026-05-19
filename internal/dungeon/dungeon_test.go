package dungeon_test

import (
	"strings"
	"testing"

	"github.com/example/dungeon/internal/config"
	"github.com/example/dungeon/internal/dungeon"
	"github.com/example/dungeon/internal/event"
	"github.com/example/dungeon/internal/report"
)

// The README example. We assert on the full output string so any drift
// in formatting fails loudly.
const readmeEvents = `[14:00:00] 1 1
[14:00:00] 2 1
[14:10:00] 2 2
[14:10:00] 3 2
[14:11:00] 2 5
[14:12:00] 3 3
[14:14:00] 2 3
[14:27:00] 2 11 60
[14:29:00] 2 11 50
[14:40:00] 1 2
[14:41:00] 1 3
[14:44:00] 1 11 50
[14:45:00] 1 3
[14:48:00] 1 4
[14:48:00] 1 6
[14:49:00] 1 11 25
[14:49:02] 1 10 80
[14:50:00] 1 11 65
[14:59:00] 1 7
[15:04:00] 1 8
`

const readmeConfig = `{"Floors": 2, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 2}`

const wantStream = `[14:00:00] Player [1] registered
[14:00:00] Player [2] registered
[14:10:00] Player [2] entered the dungeon
[14:10:00] Player [3] is disqualified
[14:11:00] Player [2] makes imposible move [5]
[14:14:00] Player [2] killed the monster
[14:27:00] Player [2] recieved [60] of damage
[14:29:00] Player [2] recieved [50] of damage
[14:29:00] Player [2] is dead
[14:40:00] Player [1] entered the dungeon
[14:41:00] Player [1] killed the monster
[14:44:00] Player [1] recieved [50] of damage
[14:45:00] Player [1] killed the monster
[14:48:00] Player [1] went to the next floor
[14:48:00] Player [1] entered the boss's floor
[14:49:00] Player [1] recieved [25] of damage
[14:49:02] Player [1] has restored [80] of health
[14:50:00] Player [1] recieved [65] of damage
[14:59:00] Player [1] killed the boss
[15:04:00] Player [1] left the dungeon
`

const wantReport = `Final report:
[SUCCESS] 1 [00:24:00, 00:05:00, 00:11:00] HP:35
[FAIL] 2 [00:19:00, 00:00:00, 00:00:00] HP:0
[DISQUAL] 3 [00:00:00, 00:00:00, 00:00:00] HP:100
`

func TestReadmeExample(t *testing.T) {
	cfg, err := config.Parse(strings.NewReader(readmeConfig))
	if err != nil {
		t.Fatal(err)
	}
	evs, err := event.Parse(strings.NewReader(readmeEvents))
	if err != nil {
		t.Fatal(err)
	}
	eng := dungeon.NewEngine(cfg)
	out := eng.Process(evs)

	var streamBuf strings.Builder
	if err := report.WriteStream(&streamBuf, out); err != nil {
		t.Fatal(err)
	}
	if got := streamBuf.String(); got != wantStream {
		t.Errorf("event stream mismatch.\n--- want ---\n%s\n--- got ---\n%s", wantStream, got)
	}

	var repBuf strings.Builder
	if err := report.FinalReport(&repBuf, eng.Players(), cfg.Floors); err != nil {
		t.Fatal(err)
	}
	if got := repBuf.String(); got != wantReport {
		t.Errorf("final report mismatch.\n--- want ---\n%s\n--- got ---\n%s", wantReport, got)
	}
}

// An empty event stream must not crash the engine. We expect the report
// header alone, no player lines.
func TestEmptyEventStream(t *testing.T) {
	cfg, err := config.Parse(strings.NewReader(readmeConfig))
	if err != nil {
		t.Fatal(err)
	}
	evs, err := event.Parse(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 0 {
		t.Fatalf("expected 0 events, got %d", len(evs))
	}

	eng := dungeon.NewEngine(cfg)
	out := eng.Process(evs)
	if len(out) != 0 {
		t.Errorf("expected 0 outgoing events, got %d", len(out))
	}
	if len(eng.Players()) != 0 {
		t.Errorf("expected 0 players, got %d", len(eng.Players()))
	}

	var buf strings.Builder
	if err := report.FinalReport(&buf, eng.Players(), cfg.Floors); err != nil {
		t.Fatal(err)
	}
	want := "Final report:\n"
	if got := buf.String(); got != want {
		t.Errorf("empty report mismatch.\nwant: %q\ngot:  %q", want, got)
	}
}
