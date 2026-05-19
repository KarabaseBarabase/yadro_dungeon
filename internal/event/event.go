package event

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/example/dungeon/internal/timefmt"
)

// входящие и исходящие события
type ID int

const (
	// Входящие
	Register      ID = 1
	EnterDungeon  ID = 2
	KillMonster   ID = 3
	NextFloor     ID = 4
	PrevFloor     ID = 5
	EnterBoss     ID = 6
	KillBoss      ID = 7
	LeaveDungeon  ID = 8
	CannotProceed ID = 9
	Heal          ID = 10
	Damage        ID = 11

	// Исходящие
	Disqualified  ID = 31
	Dead          ID = 32
	ImpossibleMov ID = 33
)

// тру, если id является одним из задокументированных идентификаторов входящих событий
// Исходящие идентификаторы генерируются системой, а не потребляются.
func isValidIncoming(id ID) bool {
	return id >= Register && id <= Damage
}

// имеет ли входящее событие доп параметр
// только события 9, 10 и 11 имеют доп параметр, у остальных не должно быть завершающих данных
func expectsExtra(id ID) bool {
	switch id {
	case CannotProceed, Heal, Damage:
		return true
	}
	return false
}

// одна разобранная строка из потока событий
type Incoming struct {
	Time     time.Duration // время с полуночи
	PlayerID int
	EventID  ID
	Extra    string // необработанный остаток строки, мб пустым / многословным / числовым
}

// то, что генерирует отчёт
// передаём ID, чтобы уровень отчётасам управлял форматированием
type Outgoing struct {
	Time     time.Duration
	PlayerID int
	EventID  ID
	// Extra повторяет входящий Extra для событий отражения (damage/heal/cannot)
	// Для 33 (impossible move) содержит строковое представление ошибочного идентификатора входящего события
	Extra string
}

// ExtraInt разбирает Extra как неотрицательное целое число.
// для значений урона/лечения
func (i Incoming) ExtraInt() (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(i.Extra))
	if err != nil {
		return 0, fmt.Errorf("event: неправильное числовое значение extra %q: %w", i.Extra, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("event: отрицательное значение extra %d", n)
	}
	return n, nil
}

// Parse читает события из r по одному на строку.
//
//	[ЧЧ:ММ:СС] <id игрока> <id события> [extra...]
//
// Extra захватывает всё после id события без изменений (может содержать пробелы)
// События с t(N+1) < t(N) отклоняются
func Parse(r io.Reader) ([]Incoming, error) {
	var out []Incoming
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var prev time.Duration = -1
	line := 0
	for sc.Scan() {
		line++
		raw := strings.TrimRight(sc.Text(), "\r\n")
		if strings.TrimSpace(raw) == "" {
			continue
		}
		ev, err := parseLine(raw)
		if err != nil {
			return nil, fmt.Errorf("строка %d: %w", line, err)
		}
		if prev >= 0 && ev.Time < prev {
			return nil, fmt.Errorf("строка %d: время %s идёт назад", line, timefmt.FormatClock(ev.Time))
		}
		prev = ev.Time
		out = append(out, ev)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// обрабатывает одну строку. Временная метка заключена в квадратные скобки, затем идут токены, разделённые пробелами
// Разбиваем не более чем на 4 токена, чтобы Extra сохранял любые встроенные пробелы
func parseLine(raw string) (Incoming, error) {
	if !strings.HasPrefix(raw, "[") {
		return Incoming{}, fmt.Errorf("отсутствует префикс [ЧЧ:ММ:СС] в %q", raw)
	}
	end := strings.Index(raw, "]")
	if end < 0 {
		return Incoming{}, fmt.Errorf("отсутствует закрывающая ] в %q", raw)
	}
	tstr := raw[1:end]
	t, err := timefmt.ParseClock(tstr)
	if err != nil {
		return Incoming{}, err
	}
	rest := strings.TrimSpace(raw[end+1:])
	// SplitN сохраняет хвост нетронутым для многословных extra, например причин
	parts := strings.SplitN(rest, " ", 3)
	if len(parts) < 2 {
		return Incoming{}, fmt.Errorf("после временной метки ожидается id игрока и id события, получено %q", rest)
	}
	pid, err := strconv.Atoi(parts[0])
	if err != nil || pid <= 0 {
		return Incoming{}, fmt.Errorf("неправильный id игрока %q", parts[0])
	}
	eid, err := strconv.Atoi(parts[1])
	if err != nil {
		return Incoming{}, fmt.Errorf("неправильный id события %q", parts[1])
	}
	id := ID(eid)
	// Отклоняем неизвестные и только исходящие идентификаторы на границе парсера
	if !isValidIncoming(id) {
		return Incoming{}, fmt.Errorf("неизвестный идентификатор входящего события %d (допустимые: 1..11)", eid)
	}
	extra := ""
	if len(parts) == 3 {
		extra = parts[2]
	}
	// Проверяем Extra (только 9, 10, 11)
	if expectsExtra(id) && extra == "" {
		return Incoming{}, fmt.Errorf("событие %d требует ExtraParam", eid)
	}
	if !expectsExtra(id) && extra != "" {
		return Incoming{}, fmt.Errorf("событие %d не принимает ExtraParam, получено %q", eid, extra)
	}
	return Incoming{Time: t, PlayerID: pid, EventID: id, Extra: extra}, nil
}
