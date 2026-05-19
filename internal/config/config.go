package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/example/dungeon/internal/timefmt"
)

// параметры подземелья
// Floors считает все этажи вместе с этажом с боссом (этаж босса = Floors)
type Config struct {
	Floors   int           // всего этажей, включая босса
	Monsters int           // монстров на обычном этаже
	OpenAt   time.Duration // подземелье открывается в это время суток
	CloseAt  time.Duration // OpenAt + Duration часов
}

// JSON-структура, преобразуем её в Config
type raw struct {
	Floors   int    `json:"Floors"`
	Monsters int    `json:"Monsters"`
	OpenAt   string `json:"OpenAt"`
	Duration int    `json:"Duration"` // часы
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: открыть %s: %w", path, err)
	}
	defer f.Close()
	return Parse(f)
}

func Parse(r io.Reader) (Config, error) {
	var rc raw
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rc); err != nil {
		return Config{}, fmt.Errorf("config: декодирование: %w", err)
	}
	// защита от опечаток типа "Floors": 1000000
	const (
		maxFloors   = 1000
		maxMonsters = 1000
		maxDuration = 24 // часы; при длительности более суток модель "время с полуночи" ломается
	)
	if rc.Floors < 2 {
		// Нужен как минимум 1 этаж с монстрами и 1 этаж с боссом
		return Config{}, fmt.Errorf("config: Floors должно быть >= 2, получено %d", rc.Floors)
	}
	if rc.Floors > maxFloors {
		return Config{}, fmt.Errorf("config: Floors должно быть <= %d, получено %d", maxFloors, rc.Floors)
	}
	if rc.Monsters < 1 {
		return Config{}, fmt.Errorf("config: Monsters должно быть >= 1, получено %d", rc.Monsters)
	}
	if rc.Monsters > maxMonsters {
		return Config{}, fmt.Errorf("config: Monsters должно быть <= %d, получено %d", maxMonsters, rc.Monsters)
	}
	if rc.Duration < 1 {
		return Config{}, fmt.Errorf("config: Duration должно быть >= 1, получено %d", rc.Duration)
	}
	if rc.Duration > maxDuration {
		return Config{}, fmt.Errorf("config: Duration должно быть <= %d часов, получено %d", maxDuration, rc.Duration)
	}
	openAt, err := timefmt.ParseClock(rc.OpenAt)
	if err != nil {
		return Config{}, fmt.Errorf("config: OpenAt: %w", err)
	}
	closeAt := openAt + time.Duration(rc.Duration)*time.Hour
	// Мы не отвергаем closeAt >= 24ч, временные метки "время с полуночи" за пределами 24ч всё равно работают арифметически
	// События в любом случае имеют свои временные метки
	return Config{
		Floors:   rc.Floors,
		Monsters: rc.Monsters,
		OpenAt:   openAt,
		CloseAt:  closeAt,
	}, nil
}
