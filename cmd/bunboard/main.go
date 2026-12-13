package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/agiannif/bunboard/internal/art"
	"github.com/agiannif/bunboard/internal/board"
	"github.com/agiannif/bunboard/internal/config"
	"github.com/agiannif/bunboard/internal/runner"
	"github.com/agiannif/bunboard/internal/screens"
	"github.com/agiannif/bunboard/internal/vestaboard"
	"github.com/agiannif/bunboard/internal/weather"
)

const usage = `usage: bunboard [command]

commands:
  (none)                         run the service
  --dry-run                      run the service, printing grids instead of sending
  preview [--at TIME] [SCREEN]   show what the board would display
  gallery                        show every art picture
  --help                         show this help

preview renders the active block's current screen, or SCREEN if given.
TIME is HH:MM (today) or RFC3339. Preview needs no Vestaboard token.

environment:
  BUNBOARD_TOKEN    Vestaboard Cloud API token (Read + Write); not needed for --dry-run or preview
  BUNBOARD_CONFIG   config file path (default /etc/bunboard/config.toml)
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		runService(false)
		return
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Print(usage)
	case "--dry-run":
		runService(true)
	case "preview":
		runPreview(args[1:])
	case "gallery":
		runGallery()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", args[0], usage)
		os.Exit(2)
	}
}

func loadConfig(dryRun bool) (config.Env, config.Config) {
	env, err := config.LoadEnv(os.Getenv, dryRun)
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load(env.ConfigPath, screens.Names())
	if err != nil {
		log.Fatal(err)
	}
	return env, cfg
}

func fetchWeather(cfg config.Config) func(context.Context) (weather.Report, error) {
	client := weather.NewClient()
	return func(ctx context.Context) (weather.Report, error) {
		return client.Fetch(ctx, cfg.Latitude, cfg.Longitude, cfg.Units, cfg.Timezone)
	}
}

func runService(dryRun bool) {
	env, cfg := loadConfig(dryRun)
	logger := log.Default()
	logStartup(logger, cfg, dryRun)

	var b runner.Board = vestaboard.New(env.Token)
	if dryRun {
		b = runner.NewLogBoard(os.Stdout)
	}
	cache := weather.NewCache(fetchWeather(cfg), 30*time.Minute, logger)
	r := &runner.Runner{
		Cfg:     cfg,
		Screens: screens.Registry,
		Board:   b,
		Weather: cache.Get,
		Log:     logger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	r.Run(ctx, time.Minute)
	logger.Print("stopping")
}

func logStartup(logger *log.Logger, cfg config.Config, dryRun bool) {
	var blocks []string
	for _, b := range cfg.Blocks {
		rotate := "hold"
		if b.Rotate > 0 {
			rotate = "every " + b.Rotate.String()
		}
		name := b.Name
		if days := b.DayNames(); days != "" {
			name += " (" + days + ")"
		}
		blocks = append(blocks, fmt.Sprintf("%s %02d:%02d %v %s", name, b.Start/60, b.Start%60, b.Screens, rotate))
	}
	mode := ""
	if dryRun {
		mode = " (dry run)"
	}
	logger.Printf("bunboard starting%s: timezone %s, location %.2f,%.2f, %s, manual backoff %s",
		mode, cfg.Timezone, cfg.Latitude, cfg.Longitude, cfg.Units, cfg.ManualBackoff)
	logger.Printf("blocks: %s", strings.Join(blocks, "; "))
}

func runPreview(args []string) {
	fs := flag.NewFlagSet("preview", flag.ExitOnError)
	at := fs.String("at", "", "time to preview: HH:MM (today) or RFC3339")
	fs.Parse(args)

	_, cfg := loadConfig(true)
	now, err := parseAt(*at, cfg.Timezone)
	if err != nil {
		log.Fatal(err)
	}

	report, err := fetchWeather(cfg)(context.Background())
	hasWeather := err == nil
	if err != nil {
		fmt.Fprintf(os.Stderr, "weather unavailable: %v\n", err)
	}

	if name := fs.Arg(0); name != "" {
		screen, ok := screens.Registry[name]
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown screen %q (known: %s)\n", name, strings.Join(screens.Names(), ", "))
			os.Exit(2)
		}
		ctx, _ := runner.ScreenContext(cfg, now, report, hasWeather)
		g, ok := screen(ctx)
		if !ok {
			fmt.Printf("screen %q has nothing to show right now\n", name)
			return
		}
		fmt.Print(board.Render(g))
		return
	}

	g, ok, inst := runner.Plan(cfg, screens.Registry, now, report, hasWeather)
	fmt.Printf("%s: block %s, slot %d\n", now.Format("Mon Jan 2 15:04"), inst.Block.Name, runner.Slot(inst, now.In(cfg.Timezone)))
	if !ok {
		fmt.Println("nothing to show (the board keeps what it has)")
		return
	}
	fmt.Print(board.Render(g))
}

func parseAt(s string, tz *time.Location) (time.Time, error) {
	if s == "" {
		return time.Now().In(tz), nil
	}
	if t, err := time.ParseInLocation("15:04", s, tz); err == nil {
		y, m, d := time.Now().In(tz).Date()
		return time.Date(y, m, d, t.Hour(), t.Minute(), 0, 0, tz), nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid --at %q: use HH:MM or RFC3339", s)
	}
	return t.In(tz), nil
}

func runGallery() {
	section := ""
	for _, p := range art.Pictures {
		if p.Theme != section {
			section = p.Theme
			fmt.Printf("\n== %s ==\n", section)
		}
		fmt.Printf("\n%s (%s)\n%s", p.Name, p.Tag, board.Render(p.Grid))
	}
}
