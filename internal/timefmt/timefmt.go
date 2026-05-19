package timefmt

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// парсит "ЧЧ:ММ:СС" в time.Duration с полуночи
// Ведущие нули требуются спецификацией; диапазоны всё же допускаются 0..23 / 0..59, но отклоняем некорректный ввод

func ParseClock(s string) (time.Duration, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("timefmt: ожидается ЧЧ:ММ:СС, получено %q", s)
	}
	if len(parts[0]) != 2 || len(parts[1]) != 2 || len(parts[2]) != 2 {
		return 0, fmt.Errorf("timefmt: каждый компонент должен состоять из 2 цифр, получено %q", s)
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, fmt.Errorf("timefmt: некорректные часы в %q", s)
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, fmt.Errorf("timefmt: некорректные минуты в %q", s)
	}
	sec, err := strconv.Atoi(parts[2])
	if err != nil || sec < 0 || sec > 59 {
		return 0, fmt.Errorf("timefmt: некорректные секунды в %q", s)
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(sec)*time.Second, nil
}

// преобразует Duration в формат ЧЧ:ММ:СС, отбрасывая доли секунд
// Отрицательные продолжительности приводятся к нулю
func FormatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d / time.Second)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
