// Package config loads and validates bunboard's TOML config file.
package config

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/agiannif/bunboard/internal/board"
)

const maxChoresPerDay = 2

type Config struct {
	Timezone            *time.Location
	Units               string // "fahrenheit" or "celsius"
	ManualBackoff       time.Duration
	Latitude, Longitude float64
	Blocks              []Block // sorted by Start
	Chores              []Chore
}

// Block is one part of the day and the screens it shows.
type Block struct {
	Name    string
	Start   int           // minutes after midnight
	Rotate  time.Duration // 0 means show one screen and hold it
	Screens []string
	// Fallback is shown only when none of Screens has anything to show.
	// Empty means keep whatever the board has.
	Fallback string
	// Days limits the block to these weekdays; empty means every day.
	Days []time.Weekday
}

// RunsOn reports whether the block runs on weekday.
func (b Block) RunsOn(weekday time.Weekday) bool {
	return len(b.Days) == 0 || slices.Contains(b.Days, weekday)
}

// DayNames lists the block's days as written in the config, like
// "sat,sun", or "" for a block that runs every day.
func (b Block) DayNames() string {
	names := make([]string, len(b.Days))
	for i, d := range b.Days {
		names[i] = strings.ToLower(d.String()[:3])
	}
	return strings.Join(names, ",")
}

type rawConfig struct {
	Timezone      string `toml:"timezone"`
	Units         string `toml:"units"`
	ManualBackoff string `toml:"manual_backoff"`
	Location      struct {
		Latitude  float64 `toml:"latitude"`
		Longitude float64 `toml:"longitude"`
	} `toml:"location"`
	Blocks []struct {
		Name     string    `toml:"name"`
		Start    string    `toml:"start"`
		Rotate   string    `toml:"rotate"`
		Screens  []string  `toml:"screens"`
		Fallback string    `toml:"fallback"`
		Days     *[]string `toml:"days"`
	} `toml:"block"`
	Chores []struct {
		Name        string `toml:"name"`
		Day         string `toml:"day"`
		EveryWeeks  *int   `toml:"every_weeks"`
		Starting    string `toml:"starting"`
		NightBefore bool   `toml:"night_before"`
	} `toml:"chore"`
}

var weekdays = map[string]time.Weekday{
	"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday,
	"thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday,
}

// Load reads and validates the config file at path. knownScreens is the list
// of screen names blocks may reference.
func Load(path string, knownScreens []string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	cfg, err := Parse(data, knownScreens)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Parse validates TOML config data.
func Parse(data []byte, knownScreens []string) (Config, error) {
	var raw rawConfig
	md, err := toml.Decode(string(data), &raw)
	if err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	// Catch typos and leftover settings instead of silently ignoring them.
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return Config{}, fmt.Errorf("unknown setting %q", undecoded[0].String())
	}

	cfg := Config{
		Latitude:  raw.Location.Latitude,
		Longitude: raw.Location.Longitude,
	}

	tz, err := time.LoadLocation(raw.Timezone)
	if err != nil || raw.Timezone == "" {
		return Config{}, fmt.Errorf("invalid timezone %q", raw.Timezone)
	}
	cfg.Timezone = tz

	cfg.Units = raw.Units
	if cfg.Units == "" {
		cfg.Units = "fahrenheit"
	}
	if cfg.Units != "fahrenheit" && cfg.Units != "celsius" {
		return Config{}, fmt.Errorf("invalid units %q: use \"fahrenheit\" or \"celsius\"", raw.Units)
	}

	cfg.ManualBackoff = 2 * time.Hour
	if raw.ManualBackoff != "" {
		d, err := time.ParseDuration(raw.ManualBackoff)
		if err != nil || d < 0 {
			return Config{}, fmt.Errorf("invalid manual_backoff %q: use a duration like \"2h\"", raw.ManualBackoff)
		}
		cfg.ManualBackoff = d
	}

	if len(raw.Blocks) == 0 {
		return Config{}, fmt.Errorf("config needs at least one block")
	}
	type dayStart struct {
		day   time.Weekday
		start int
	}
	starts := map[dayStart]string{}
	for _, rb := range raw.Blocks {
		b := Block{Name: rb.Name, Screens: rb.Screens, Fallback: rb.Fallback}
		start, err := time.Parse("15:04", rb.Start)
		if err != nil {
			return Config{}, fmt.Errorf("block %q: invalid start %q: use HH:MM", rb.Name, rb.Start)
		}
		b.Start = start.Hour()*60 + start.Minute()
		if rb.Days != nil {
			if len(*rb.Days) == 0 {
				return Config{}, fmt.Errorf("block %q: days is empty: list days like [\"sat\", \"sun\"], or leave it out for every day", rb.Name)
			}
			for _, name := range *rb.Days {
				wd, ok := weekdays[name]
				if !ok {
					return Config{}, fmt.Errorf("block %q: unknown day %q: use mon, tue, wed, thu, fri, sat, sun", rb.Name, name)
				}
				b.Days = append(b.Days, wd)
			}
		}
		for wd := time.Sunday; wd <= time.Saturday; wd++ {
			if !b.RunsOn(wd) {
				continue
			}
			key := dayStart{wd, b.Start}
			if other, dup := starts[key]; dup {
				return Config{}, fmt.Errorf("block %q: duplicate start %s on %s (also used by %q)", rb.Name, rb.Start, wd, other)
			}
			starts[key] = rb.Name
		}
		if rb.Rotate != "" {
			d, err := time.ParseDuration(rb.Rotate)
			if err != nil || d < 0 {
				return Config{}, fmt.Errorf("block %q: invalid rotate %q: use a duration like \"10m\"", rb.Name, rb.Rotate)
			}
			b.Rotate = d
		}
		if len(b.Screens) == 0 {
			return Config{}, fmt.Errorf("block %q: no screens", rb.Name)
		}
		for _, s := range b.Screens {
			if !slices.Contains(knownScreens, s) {
				return Config{}, fmt.Errorf("block %q: unknown screen %q (known: %s)", rb.Name, s, strings.Join(knownScreens, ", "))
			}
		}
		if b.Fallback != "" && !slices.Contains(knownScreens, b.Fallback) {
			return Config{}, fmt.Errorf("block %q: unknown fallback screen %q (known: %s)", rb.Name, b.Fallback, strings.Join(knownScreens, ", "))
		}
		cfg.Blocks = append(cfg.Blocks, b)
	}
	sort.SliceStable(cfg.Blocks, func(i, j int) bool { return cfg.Blocks[i].Start < cfg.Blocks[j].Start })

	perDay := map[time.Weekday]int{}
	for _, rc := range raw.Chores {
		ch := Chore{Name: strings.ToUpper(rc.Name), EveryWeeks: 1, NightBefore: rc.NightBefore}
		if rc.Name == "" {
			return Config{}, fmt.Errorf("chore needs a name")
		}
		if err := checkText(rc.Name); err != nil {
			return Config{}, fmt.Errorf("chore %q: %w", rc.Name, err)
		}
		wd, ok := weekdays[rc.Day]
		if !ok {
			return Config{}, fmt.Errorf("chore %q: unknown day %q: use mon, tue, wed, thu, fri, sat, sun", rc.Name, rc.Day)
		}
		ch.Day = wd
		if rc.EveryWeeks != nil {
			if *rc.EveryWeeks < 1 {
				return Config{}, fmt.Errorf("chore %q: every_weeks must be 1 or more", rc.Name)
			}
			ch.EveryWeeks = *rc.EveryWeeks
		}
		if rc.Starting != "" {
			start, err := time.ParseInLocation("2006-01-02", rc.Starting, cfg.Timezone)
			if err != nil {
				return Config{}, fmt.Errorf("chore %q: invalid starting %q: use YYYY-MM-DD", rc.Name, rc.Starting)
			}
			if start.Weekday() != wd {
				return Config{}, fmt.Errorf("chore %q: starting %s is not a %s", rc.Name, rc.Starting, rc.Day)
			}
			ch.Starting = start
		}
		if ch.EveryWeeks > 1 && ch.Starting.IsZero() {
			return Config{}, fmt.Errorf("chore %q: every_weeks needs a starting date to know which weeks are on", rc.Name)
		}
		perDay[wd]++
		if perDay[wd] > maxChoresPerDay {
			return Config{}, fmt.Errorf("chores on %s: more than 2 chores (the board has room for 2)", rc.Day)
		}
		cfg.Chores = append(cfg.Chores, ch)
	}

	return cfg, nil
}

// checkText rejects text that won't fit in one row or can't be shown.
func checkText(s string) error {
	if len([]rune(s)) > board.Cols {
		return fmt.Errorf("longer than 15 characters")
	}
	if !board.Supported(s) {
		return fmt.Errorf("unsupported character (use letters, digits, and ! @ # $ ( ) - + & = ; : ' \" %% , . / ?)")
	}
	return nil
}
