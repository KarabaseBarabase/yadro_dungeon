package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/example/dungeon/internal/config"
	"github.com/example/dungeon/internal/dungeon"
	"github.com/example/dungeon/internal/event"
	"github.com/example/dungeon/internal/report"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config JSON")
	eventsPath := flag.String("events", "", "path to events file (default: stdin)")
	flag.Parse()

	if err := run(*cfgPath, *eventsPath, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(cfgPath, eventsPath string, out io.Writer) error {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	var src io.Reader = os.Stdin
	if eventsPath != "" {
		f, err := os.Open(eventsPath)
		if err != nil {
			return fmt.Errorf("open events: %w", err)
		}
		defer f.Close()
		src = f
	}

	evs, err := event.Parse(src)
	if err != nil {
		return fmt.Errorf("parse events: %w", err)
	}

	eng := dungeon.NewEngine(cfg)
	outgoing := eng.Process(evs)

	if err := report.WriteStream(out, outgoing); err != nil {
		return err
	}
	return report.FinalReport(out, eng.Players(), cfg.Floors)
}
