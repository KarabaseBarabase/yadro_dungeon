package player

import (
	"testing"
	"time"

	"github.com/example/dungeon/internal/event"
)

func at(h, m, s int) time.Duration {
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second
}

// applyAll feeds a slice of events and returns concatenated outgoing.
func applyAll(p *Player, evs []event.Incoming) []event.Outgoing {
	var out []event.Outgoing
	for _, e := range evs {
		out = append(out, p.Apply(e)...)
	}
	return out
}

func TestUnregisteredIsDisqualified(t *testing.T) {
	p := New(3, 2, 2)
	out := p.Apply(event.Incoming{Time: at(14, 10, 0), PlayerID: 3, EventID: event.EnterDungeon})
	if len(out) != 1 || out[0].EventID != event.Disqualified {
		t.Fatalf("expected disqualification, got %+v", out)
	}
	if p.State != Disqual {
		t.Errorf("state=%v want Disqual", p.State)
	}
	// Further events are silent.
	out = p.Apply(event.Incoming{Time: at(14, 11, 0), PlayerID: 3, EventID: event.KillMonster})
	if len(out) != 0 {
		t.Errorf("expected no further output, got %+v", out)
	}
}

func TestImpossiblePrevFromGroundFloor(t *testing.T) {
	p := New(2, 2, 2)
	p.Apply(event.Incoming{Time: at(14, 0, 0), PlayerID: 2, EventID: event.Register})
	p.Apply(event.Incoming{Time: at(14, 10, 0), PlayerID: 2, EventID: event.EnterDungeon})
	out := p.Apply(event.Incoming{Time: at(14, 11, 0), PlayerID: 2, EventID: event.PrevFloor})
	if len(out) != 1 || out[0].EventID != event.ImpossibleMov {
		t.Fatalf("expected impossible move, got %+v", out)
	}
	if out[0].Extra != "5" {
		t.Errorf("expected extra=5 (the bad event id), got %q", out[0].Extra)
	}
	// State must not advance.
	if p.Floor != 1 {
		t.Errorf("floor changed to %d", p.Floor)
	}
}

func TestDeathOnDamage(t *testing.T) {
	p := New(2, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 2, EventID: event.Register},
		{Time: at(14, 10, 0), PlayerID: 2, EventID: event.EnterDungeon},
		{Time: at(14, 27, 0), PlayerID: 2, EventID: event.Damage, Extra: "60"},
	})
	out := p.Apply(event.Incoming{Time: at(14, 29, 0), PlayerID: 2, EventID: event.Damage, Extra: "50"})
	if len(out) != 2 {
		t.Fatalf("want 2 events (damage + dead), got %+v", out)
	}
	if out[0].EventID != event.Damage || out[1].EventID != event.Dead {
		t.Errorf("wrong sequence: %+v", out)
	}
	if p.HP != 0 || p.State != Fail {
		t.Errorf("hp=%d state=%v", p.HP, p.State)
	}
}

func TestHealClampsAt100(t *testing.T) {
	p := New(1, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 10, 0), PlayerID: 1, EventID: event.EnterDungeon},
		{Time: at(14, 20, 0), PlayerID: 1, EventID: event.Damage, Extra: "25"},  // 75
		{Time: at(14, 21, 0), PlayerID: 1, EventID: event.Heal, Extra: "80"},    // would be 155, clamp to 100
	})
	if p.HP != 100 {
		t.Errorf("HP not clamped: %d", p.HP)
	}
}

func TestFloorClearTimingAndAverage(t *testing.T) {
	// Floors=3 → floors 1,2 are monster, floor 3 is boss. Monsters=2.
	p := New(1, 3, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.EnterDungeon},
		// Floor 1: clear in 10 min
		{Time: at(14, 5, 0), PlayerID: 1, EventID: event.KillMonster},
		{Time: at(14, 10, 0), PlayerID: 1, EventID: event.KillMonster},
		// Linger on floor 1 — should NOT add to floor time (rule 6).
		{Time: at(14, 15, 0), PlayerID: 1, EventID: event.NextFloor},
		// Floor 2: clear in 5 min
		{Time: at(14, 18, 0), PlayerID: 1, EventID: event.KillMonster},
		{Time: at(14, 20, 0), PlayerID: 1, EventID: event.KillMonster},
		{Time: at(14, 21, 0), PlayerID: 1, EventID: event.NextFloor},
		{Time: at(14, 21, 0), PlayerID: 1, EventID: event.EnterBoss},
		{Time: at(14, 30, 0), PlayerID: 1, EventID: event.KillBoss},
		{Time: at(14, 31, 0), PlayerID: 1, EventID: event.LeaveDungeon},
	})
	if p.State != Success {
		t.Fatalf("want Success, got %v", p.State)
	}
	if len(p.FloorTimes) != 2 {
		t.Fatalf("want 2 floor times, got %v", p.FloorTimes)
	}
	if p.FloorTimes[0] != 10*time.Minute {
		t.Errorf("floor1 time = %v, want 10m", p.FloorTimes[0])
	}
	if p.FloorTimes[1] != 5*time.Minute {
		t.Errorf("floor2 time = %v, want 5m", p.FloorTimes[1])
	}
	if p.BossTime != 9*time.Minute {
		t.Errorf("boss time = %v, want 9m", p.BossTime)
	}
	if p.AvgFloorTime() != 7*time.Minute+30*time.Second {
		t.Errorf("avg = %v, want 7m30s", p.AvgFloorTime())
	}
	if p.TotalTime() != 31*time.Minute {
		t.Errorf("total = %v, want 31m", p.TotalTime())
	}
}

func TestCannotProceedDisqualifies(t *testing.T) {
	p := New(5, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 5, EventID: event.Register},
		{Time: at(14, 10, 0), PlayerID: 5, EventID: event.EnterDungeon},
	})
	out := p.Apply(event.Incoming{Time: at(14, 30, 0), PlayerID: 5, EventID: event.CannotProceed, Extra: "lost internet"})
	if len(out) != 2 || out[1].EventID != event.Disqualified {
		t.Fatalf("want cannot+disqual, got %+v", out)
	}
	if p.State != Disqual {
		t.Errorf("state = %v, want Disqual", p.State)
	}
}

func TestKillMonsterOnBossFloorImpossible(t *testing.T) {
	p := New(1, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.EnterDungeon},
		{Time: at(14, 1, 0), PlayerID: 1, EventID: event.KillMonster},
		{Time: at(14, 2, 0), PlayerID: 1, EventID: event.KillMonster},
		{Time: at(14, 3, 0), PlayerID: 1, EventID: event.NextFloor},
		{Time: at(14, 3, 0), PlayerID: 1, EventID: event.EnterBoss},
	})
	out := p.Apply(event.Incoming{Time: at(14, 4, 0), PlayerID: 1, EventID: event.KillMonster})
	if len(out) != 1 || out[0].EventID != event.ImpossibleMov {
		t.Fatalf("want impossible, got %+v", out)
	}
}

func TestNextFloorWithoutClearImpossible(t *testing.T) {
	p := New(1, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.EnterDungeon},
		{Time: at(14, 1, 0), PlayerID: 1, EventID: event.KillMonster},
		// One monster left.
	})
	out := p.Apply(event.Incoming{Time: at(14, 2, 0), PlayerID: 1, EventID: event.NextFloor})
	if len(out) != 1 || out[0].EventID != event.ImpossibleMov {
		t.Fatalf("want impossible, got %+v", out)
	}
}

func TestLeaveWithoutClearIsFail(t *testing.T) {
	p := New(1, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.EnterDungeon},
	})
	out := p.Apply(event.Incoming{Time: at(14, 5, 0), PlayerID: 1, EventID: event.LeaveDungeon})
	if len(out) != 1 || out[0].EventID != event.LeaveDungeon {
		t.Fatalf("want leave, got %+v", out)
	}
	if p.State != Fail {
		t.Errorf("state = %v, want Fail", p.State)
	}
}

func TestTimeout(t *testing.T) {
	p := New(1, 2, 2)
	applyAll(p, []event.Incoming{
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register},
		{Time: at(14, 0, 0), PlayerID: 1, EventID: event.EnterDungeon},
	})
	p.Timeout(at(16, 5, 0))
	if p.State != Fail {
		t.Errorf("state = %v, want Fail after timeout", p.State)
	}
	if p.EndTime != at(16, 5, 0) {
		t.Errorf("end time wrong: %v", p.EndTime)
	}
}

// Double registration must not produce output and must not corrupt state.
// We treat it as idempotent rather than impossible — the spec doesn't say
// either way, and silent idempotency is the more forgiving default.
func TestDoubleRegistrationIsIdempotent(t *testing.T) {
	p := New(1, 2, 2)
	out1 := p.Apply(event.Incoming{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register})
	if len(out1) != 1 || out1[0].EventID != event.Register {
		t.Fatalf("first registration: want 1 register event, got %+v", out1)
	}
	if !p.Registered {
		t.Fatal("not marked registered after first event")
	}

	// Second register: no output, state unchanged.
	out2 := p.Apply(event.Incoming{Time: at(14, 0, 1), PlayerID: 1, EventID: event.Register})
	if len(out2) != 0 {
		t.Errorf("second registration: want no output, got %+v", out2)
	}
	if !p.Registered || p.State != Active {
		t.Errorf("state corrupted: registered=%v state=%v", p.Registered, p.State)
	}

	// Confirm the player can still enter the dungeon normally.
	out3 := p.Apply(event.Incoming{Time: at(14, 10, 0), PlayerID: 1, EventID: event.EnterDungeon})
	if len(out3) != 1 || out3[0].EventID != event.EnterDungeon {
		t.Errorf("entry after double-register failed: %+v", out3)
	}
	if !p.InDungeon || p.Floor != 1 {
		t.Errorf("dungeon state wrong: inDungeon=%v floor=%d", p.InDungeon, p.Floor)
	}
}

// Heal and damage before entering the dungeon must be rejected as
// impossible moves. The player's HP must not change.
func TestHealAndDamageBeforeDungeonEntryAreImpossible(t *testing.T) {
	p := New(1, 2, 2)
	p.Apply(event.Incoming{Time: at(14, 0, 0), PlayerID: 1, EventID: event.Register})

	// Heal while outside the dungeon.
	out := p.Apply(event.Incoming{Time: at(14, 1, 0), PlayerID: 1, EventID: event.Heal, Extra: "30"})
	if len(out) != 1 || out[0].EventID != event.ImpossibleMov {
		t.Errorf("heal-before-entry: want impossible, got %+v", out)
	}
	if out[0].Extra != "10" {
		t.Errorf("heal-before-entry: want offending id 10 in extra, got %q", out[0].Extra)
	}
	if p.HP != 100 {
		t.Errorf("heal-before-entry mutated HP: %d", p.HP)
	}

	// Damage while outside the dungeon.
	out = p.Apply(event.Incoming{Time: at(14, 2, 0), PlayerID: 1, EventID: event.Damage, Extra: "20"})
	if len(out) != 1 || out[0].EventID != event.ImpossibleMov {
		t.Errorf("damage-before-entry: want impossible, got %+v", out)
	}
	if out[0].Extra != "11" {
		t.Errorf("damage-before-entry: want offending id 11 in extra, got %q", out[0].Extra)
	}
	if p.HP != 100 {
		t.Errorf("damage-before-entry mutated HP: %d", p.HP)
	}
	if p.State != Active {
		t.Errorf("damage-before-entry changed state: %v", p.State)
	}

	// And the player can still enter normally afterwards.
	out = p.Apply(event.Incoming{Time: at(14, 10, 0), PlayerID: 1, EventID: event.EnterDungeon})
	if len(out) != 1 || out[0].EventID != event.EnterDungeon {
		t.Errorf("entry after rejected heal/damage failed: %+v", out)
	}
}
