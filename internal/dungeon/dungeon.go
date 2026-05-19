package dungeon

import (
	"sort"
	"time"

	"github.com/example/dungeon/internal/config"
	"github.com/example/dungeon/internal/event"
	"github.com/example/dungeon/internal/player"
)

// обрабатывает входящие события
//
// Для параллельной обработки разделить по PlayerID на несколько движков и затем объединить их исходящие потоки по времени
type Engine struct {
	cfg     config.Config
	players map[int]*player.Player
	order   []int // отслеживает порядок первого появления игроков
}

func NewEngine(cfg config.Config) *Engine {
	return &Engine{
		cfg:     cfg,
		players: make(map[int]*player.Player),
	}
}

// берёт все события и возвращает упорядоченный по времени исходящий поток
// События, происходящие строго после CloseAt, отбрасываются
// любой игрок, находящийся внутри в момент CloseAt, переводится по таймауту в состояние FAIL
func (e *Engine) Process(in []event.Incoming) []event.Outgoing {
	var out []event.Outgoing
	timedOut := false
	for _, ev := range in {
		// таймаут перед первым событием после CloseAt, чтобы закрытие произошло в нужный момент, а не при следующем событии
		if !timedOut && ev.Time > e.cfg.CloseAt {
			e.applyTimeout()
			timedOut = true
		}
		if ev.Time > e.cfg.CloseAt {
			// после закрытия пропускаем
			continue
		}
		p := e.getOrCreate(ev.PlayerID)
		out = append(out, p.Apply(ev)...)
	}
	if !timedOut {
		e.applyTimeout()
	}
	return out
}

// возвращает всех известных игроков в порядке первого появления (для отчёта)
func (e *Engine) Players() []*player.Player {
	res := make([]*player.Player, 0, len(e.players))
	for _, id := range e.order {
		res = append(res, e.players[id])
	}
	return res
}

func (e *Engine) getOrCreate(id int) *player.Player {
	if p, ok := e.players[id]; ok {
		return p
	}
	p := player.New(id, e.cfg.Floors, e.cfg.Monsters)
	e.players[id] = p
	e.order = append(e.order, id)
	return p
}

func (e *Engine) applyTimeout() {
	ids := make([]int, 0, len(e.players))
	for id := range e.players {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		e.players[id].Timeout(e.cfg.CloseAt)
	}
}

// возвращает время как продолжительность с полуночи
// для читаемости тестов
func At(h, m, s int) time.Duration {
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second
}
