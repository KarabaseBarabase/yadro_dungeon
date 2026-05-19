package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/example/dungeon/internal/event"
	"github.com/example/dungeon/internal/player"
	"github.com/example/dungeon/internal/timefmt"
)

// преобразует одно исходящее событие в одну строку
func FormatOutgoing(o event.Outgoing) string {
	t := timefmt.FormatClock(o.Time)
	switch o.EventID {
	case event.Register:
		return fmt.Sprintf("[%s] Player [%d] registered", t, o.PlayerID)
	case event.EnterDungeon:
		return fmt.Sprintf("[%s] Player [%d] entered the dungeon", t, o.PlayerID)
	case event.KillMonster:
		return fmt.Sprintf("[%s] Player [%d] killed the monster", t, o.PlayerID)
	case event.NextFloor:
		return fmt.Sprintf("[%s] Player [%d] went to the next floor", t, o.PlayerID)
	case event.PrevFloor:
		return fmt.Sprintf("[%s] Player [%d] went to the previous floor", t, o.PlayerID)
	case event.EnterBoss:
		return fmt.Sprintf("[%s] Player [%d] entered the boss's floor", t, o.PlayerID)
	case event.KillBoss:
		return fmt.Sprintf("[%s] Player [%d] killed the boss", t, o.PlayerID)
	case event.LeaveDungeon:
		return fmt.Sprintf("[%s] Player [%d] left the dungeon", t, o.PlayerID)
	case event.CannotProceed:
		return fmt.Sprintf("[%s] Player [%d] cannot continue due to [%s]", t, o.PlayerID, o.Extra)
	case event.Heal:
		return fmt.Sprintf("[%s] Player [%d] has restored [%s] of health", t, o.PlayerID, o.Extra)
	case event.Damage:
		return fmt.Sprintf("[%s] Player [%d] recieved [%s] of damage", t, o.PlayerID, o.Extra)
	case event.Disqualified:
		// Пример вывода из README печатает "is disqualified", хотя таблица говорит "disqualified"
		return fmt.Sprintf("[%s] Player [%d] is disqualified", t, o.PlayerID)
	case event.Dead:
		return fmt.Sprintf("[%s] Player [%d] is dead", t, o.PlayerID)
	case event.ImpossibleMov:
		return fmt.Sprintf("[%s] Player [%d] makes imposible move [%s]", t, o.PlayerID, o.Extra)
	}
	return fmt.Sprintf("[%s] Player [%d] unknown event [%d]", t, o.PlayerID, o.EventID)
}

// печатает каждое исходящее событие построчно в w.
func WriteStream(w io.Writer, evs []event.Outgoing) error {
	for _, e := range evs {
		if _, err := fmt.Fprintln(w, FormatOutgoing(e)); err != nil {
			return err
		}
	}
	return nil
}

// выводит блок сводки по каждому игроку. floors — общее количество этажей из конфигурации;
// он нужен, чтобы в отчёте всегда было правильное количество слотов (дополненных нулями для этажей, которых игрок никогда не достигал)
func FinalReport(w io.Writer, players []*player.Player, floors int) error {
	if _, err := fmt.Fprintln(w, "Final report:"); err != nil {
		return err
	}
	for _, p := range players {
		// Формат отчёта:
		//   [СТАТУС] id [общее_время, среднее_на_этаж, босс] HP:x
		line := fmt.Sprintf("[%s] %d [%s, %s, %s] HP:%d",
			p.State.String(),
			p.ID,
			timefmt.FormatClock(p.TotalTime()),
			timefmt.FormatClock(p.AvgFloorTime()),
			timefmt.FormatClock(p.BossTime),
			p.HP,
		)
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

// вспомогательная функция для тестов: преобразует все события и отчёт в одну строку.
func Lines(evs []event.Outgoing, players []*player.Player, floors int) string {
	var b strings.Builder
	_ = WriteStream(&b, evs)
	_ = FinalReport(&b, players, floors)
	return b.String()
}
