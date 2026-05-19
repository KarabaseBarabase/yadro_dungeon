package player

import (
	"time"

	"github.com/example/dungeon/internal/event"
)

// представляет конечный исход (или Active, пока забег продолжается)
type State int

const (
	Active State = iota
	Success
	Fail
	Disqual
)

func (s State) String() string {
	switch s {
	case Success:
		return "SUCCESS"
	case Fail:
		return "FAIL"
	case Disqual:
		return "DISQUAL"
	}
	return "ACTIVE"
}

// Player хранит состояние во время забега. Поля экспортируются, чтобы пакет отчёта
// мог форматировать их без неудобной поверхности доступа.
type Player struct {
	ID         int
	State      State
	Registered bool
	InDungeon  bool
	HP         int

	floorsTotal  int // включает этаж с боссом
	monstersInit int // монстров на обычном этаже

	Floor        int // 1..floorsTotal; имеет смысл только когда InDungeon
	MonstersLeft int // на текущем этаже; 0 на этаже с боссом
	BossKilled   bool

	// Тайминг
	EnterTime  time.Duration // когда игрок вошёл в подземелье (событие 2)
	EndTime    time.Duration // когда забег завершился (выход/смерть/дисквал/таймаут)
	floorEnter time.Duration // когда текущий этаж был начат
	bossEnter  time.Duration // когда этаж с боссом был начат (для тайминга убийства босса)

	// Время прохождения каждого обычного этажа
	// Вместительность floorsTotal-1; мы всегда выдаём floorsTotal-1 значений в отчёте, дополняя нулями непройденные этажи
	FloorTimes []time.Duration

	// продолжительность между входом на этаж босса и убийством босса
	// Ноль, если босс никогда не был убит
	BossTime time.Duration
}

// floors и monstersPerFloor берутся из конфигурации
func New(id, floors, monstersPerFloor int) *Player {
	return &Player{
		ID:           id,
		State:        Active,
		HP:           100, // Правило 7 из README: максимум HP 100; начинаем с максимума
		floorsTotal:  floors,
		monstersInit: monstersPerFloor,
		FloorTimes:   make([]time.Duration, 0, floors-1),
	}
}

// сообщает, достиг ли игрок терминального состояния
func (p *Player) Done() bool { return p.State != Active }

// потребляет одно входящее событие и возвращает исходящие события для печати
func (p *Player) Apply(ev event.Incoming) []event.Outgoing {
	if p.Done() {
		// После завершения молчим.
		// Оркестратор всё ещё может передавать события для игроков, которые используют ID с уже завершённым забегом,
		// но мы моделируем только один забег на ID, так что норм
		return nil
	}

	// Незарегистрированные игроки дисквалифицируются при первом же событии (кроме самой регистрации)
	if !p.Registered {
		if ev.EventID == event.Register {
			p.Registered = true
			return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.Register}}
		}
		p.State = Disqual
		p.EndTime = ev.Time
		return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.Disqualified}}
	}

	switch ev.EventID {
	case event.Register:
		// Уже зарегистрирован: игнорируем. (Могло бы быть невозможное действие, но молчаание более безопасно)
		return nil
	case event.EnterDungeon:
		return p.enterDungeon(ev)
	case event.KillMonster:
		return p.killMonster(ev)
	case event.NextFloor:
		return p.nextFloor(ev)
	case event.PrevFloor:
		return p.prevFloor(ev)
	case event.EnterBoss:
		return p.enterBoss(ev)
	case event.KillBoss:
		return p.killBoss(ev)
	case event.LeaveDungeon:
		return p.leave(ev)
	case event.CannotProceed:
		return p.cannotProceed(ev)
	case event.Heal:
		return p.heal(ev)
	case event.Damage:
		return p.damage(ev)
	}
	return p.impossible(ev)
}

// завершает игрока, находящегося в подземелье, когда подземелье закрывается
// это считается FAIL (правила 2.3 + 5 не завершил = не успех)
func (p *Player) Timeout(at time.Duration) []event.Outgoing {
	if p.Done() || !p.InDungeon {
		return nil
	}
	p.State = Fail
	p.EndTime = at
	// ничего не генерируем; итоговый отчёт отражает состояние
	return nil
}

// переходы

func (p *Player) enterDungeon(ev event.Incoming) []event.Outgoing {
	if p.InDungeon {
		return p.impossible(ev)
	}
	p.InDungeon = true
	p.Floor = 1
	p.MonstersLeft = p.monstersInit
	p.EnterTime = ev.Time
	p.floorEnter = ev.Time
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.EnterDungeon}}
}

func (p *Player) killMonster(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon || p.onBossFloor() || p.MonstersLeft == 0 {
		return p.impossible(ev)
	}
	p.MonstersLeft--
	out := []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.KillMonster}}
	if p.MonstersLeft == 0 {
		// Этаж пройден: записываем время и останавливаем таймер для этого этажа
		// (правило 6 любое время после зачистки не учитывается)
		p.FloorTimes = append(p.FloorTimes, ev.Time-p.floorEnter)
	}
	return out
}

func (p *Player) nextFloor(ev event.Incoming) []event.Outgoing {
	// Нельзя подняться, если текущий этаж не зачищен или уже на верхнем этаже
	if !p.InDungeon || p.Floor >= p.floorsTotal || (!p.onBossFloor() && p.MonstersLeft > 0) {
		return p.impossible(ev)
	}
	p.Floor++
	if p.onBossFloor() {
		p.MonstersLeft = 0 // на этаже босса нет монстров
		// floorEnter всё ещё установлено, но мы не используем его на этаже босса
		// bossEnter устанавливается отдельно, когда срабатывает событие 6
	} else {
		p.MonstersLeft = p.monstersInit
		p.floorEnter = ev.Time
	}
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.NextFloor}}
}

func (p *Player) prevFloor(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon || p.Floor <= 1 {
		return p.impossible(ev)
	}
	p.Floor--
	// Возврат на ранее зачищенный этаж: монстры остаются мёртвыми ( без возрождения)
	p.MonstersLeft = 0
	// Не сбрасываем floorEnter, тк этаж уже зачищен, время не учитывается
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.PrevFloor}}
}

func (p *Player) enterBoss(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon || !p.onBossFloor() {
		return p.impossible(ev)
	}
	p.bossEnter = ev.Time
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.EnterBoss}}
}

func (p *Player) killBoss(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon || !p.onBossFloor() || p.BossKilled {
		return p.impossible(ev)
	}
	p.BossKilled = true
	p.BossTime = ev.Time - p.bossEnter
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.KillBoss}}
}

func (p *Player) leave(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon {
		return p.impossible(ev)
	}
	p.InDungeon = false
	p.EndTime = ev.Time
	if p.allCleared() {
		p.State = Success
	} else {
		p.State = Fail
	}
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.LeaveDungeon}}
}

func (p *Player) cannotProceed(ev event.Incoming) []event.Outgoing {
	// Правило 2.2 игрок не может продолжить = забег завершается.
	// Помечаем как DISQUAL (не может продолжить или не завершил регистрацию)
	p.State = Disqual
	p.EndTime = ev.Time
	return []event.Outgoing{
		{Time: ev.Time, PlayerID: p.ID, EventID: event.CannotProceed, Extra: ev.Extra},
		{Time: ev.Time, PlayerID: p.ID, EventID: event.Disqualified},
	}
}

func (p *Player) heal(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon {
		return p.impossible(ev)
	}
	amt, err := ev.ExtraInt()
	if err != nil {
		return p.impossible(ev)
	}
	p.HP += amt
	if p.HP > 100 {
		p.HP = 100 // правило 7
	}
	return []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.Heal, Extra: ev.Extra}}
}

func (p *Player) damage(ev event.Incoming) []event.Outgoing {
	if !p.InDungeon {
		return p.impossible(ev)
	}
	amt, err := ev.ExtraInt()
	if err != nil {
		return p.impossible(ev)
	}
	p.HP -= amt
	out := []event.Outgoing{{Time: ev.Time, PlayerID: p.ID, EventID: event.Damage, Extra: ev.Extra}}
	if p.HP <= 0 {
		p.HP = 0
		p.State = Fail
		p.EndTime = ev.Time
		p.InDungeon = false
		out = append(out, event.Outgoing{Time: ev.Time, PlayerID: p.ID, EventID: event.Dead})
	}
	return out
}

func (p *Player) impossible(ev event.Incoming) []event.Outgoing {
	// Состояние не меняется
	//  передаём ID вызвавшего события через Extra, чтобы форматтер мог напечатать часть eventID события 33
	return []event.Outgoing{{
		Time:     ev.Time,
		PlayerID: p.ID,
		EventID:  event.ImpossibleMov,
		Extra:    intToStr(int(ev.EventID)),
	}}
}

// вспомогательные функции

func (p *Player) onBossFloor() bool { return p.Floor == p.floorsTotal }

// все обычные этажи зачищены И босс убит.
func (p *Player) allCleared() bool {
	if !p.BossKilled {
		return false
	}
	// Нам нужно floorsTotal-1 записей о зачищенных этажах.
	return len(p.FloorTimes) == p.floorsTotal-1
}

// возвращает время, проведённое в подземелье от входа до завершения забега
// Игрок, который так и не вошёл (до события 2), имеет нулевое время в подземелье
func (p *Player) TotalTime() time.Duration {
	if p.EnterTime == 0 || p.EndTime == 0 {
		return 0
	}
	return p.EndTime - p.EnterTime
}

// возвращает среднее время зачистки обычных этажей
// Если ни один этаж не был зачищен, возвращает ноль (00:00:00 в отчёте)
func (p *Player) AvgFloorTime() time.Duration {
	if len(p.FloorTimes) == 0 {
		return 0
	}
	var sum time.Duration
	for _, d := range p.FloorTimes {
		sum += d
	}
	return sum / time.Duration(len(p.FloorTimes))
}

// позволяет избежать импорта strconv в месте вызова для одного использования
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
