package config

import (
	"strings"
	"testing"
	"time"
)

var known = []string{"today", "chores_today", "chores_tonight", "tonight", "tomorrow", "art"}

const minimal = `
timezone = "America/Los_Angeles"
[location]
latitude = 1.5
longitude = 2.5
[[block]]
name = "only"
start = "08:00"
screens = ["today"]
`

func TestParseExample(t *testing.T) {
	cfg, err := Load("../../deployments/native/config.example.toml", known)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Blocks) != 5 {
		t.Fatalf("got %d blocks, want 5", len(cfg.Blocks))
	}
	morning := cfg.Blocks[0]
	if morning.Name != "morning" || morning.Start != 6*60+30 || morning.Rotate != 10*time.Minute {
		t.Errorf("morning = %+v", morning)
	}
	weekday, weekend := cfg.Blocks[1], cfg.Blocks[2]
	if weekday.Name != "daytime" || weekday.Rotate != 0 || !weekday.RunsOn(time.Monday) || weekday.RunsOn(time.Saturday) {
		t.Errorf("weekday daytime = %+v, want held, Mon-Fri", weekday)
	}
	if weekend.Name != "daytime" || weekend.Rotate == 0 || !weekend.RunsOn(time.Sunday) || weekend.RunsOn(time.Friday) {
		t.Errorf("weekend daytime = %+v, want rotating, Sat-Sun", weekend)
	}
	if evening := cfg.Blocks[4]; evening.Rotate != 0 || evening.Fallback != "art" {
		t.Errorf("evening = %+v, want no rotate and art fallback", evening)
	}
	if afternoon := cfg.Blocks[3]; afternoon.Fallback != "art" {
		t.Errorf("afternoon fallback = %q, want art", afternoon.Fallback)
	}
	if weekday.Fallback != "" {
		t.Errorf("daytime fallback = %q, want none", weekday.Fallback)
	}
	if cfg.ManualBackoff != 2*time.Hour {
		t.Errorf("ManualBackoff = %v", cfg.ManualBackoff)
	}
	if len(cfg.Chores) != 3 {
		t.Fatalf("got %d chores, want 3", len(cfg.Chores))
	}
	trash := cfg.Chores[0]
	if trash.Name != "TRASH" || trash.Day != time.Wednesday || trash.EveryWeeks != 1 || !trash.NightBefore {
		t.Errorf("trash = %+v", trash)
	}
	recycling := cfg.Chores[1]
	wantStart := time.Date(2026, 12, 9, 0, 0, 0, 0, cfg.Timezone)
	if recycling.EveryWeeks != 2 || !recycling.Starting.Equal(wantStart) || !recycling.NightBefore {
		t.Errorf("recycling = %+v", recycling)
	}
	if laundry := cfg.Chores[2]; laundry.Day != time.Saturday || laundry.NightBefore {
		t.Errorf("laundry = %+v", laundry)
	}
	if cfg.Timezone.String() != "America/New_York" {
		t.Errorf("timezone = %v", cfg.Timezone)
	}
	if cfg.Latitude != 40.71 || cfg.Longitude != -74.01 {
		t.Errorf("location = %v, %v", cfg.Latitude, cfg.Longitude)
	}
}

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse([]byte(minimal), known)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.Units != "fahrenheit" {
		t.Errorf("Units = %q", cfg.Units)
	}
	if cfg.ManualBackoff != 2*time.Hour {
		t.Errorf("ManualBackoff = %v", cfg.ManualBackoff)
	}
}

func TestBlocksSortedByStart(t *testing.T) {
	cfg, err := Parse([]byte(`
timezone = "UTC"
[[block]]
name = "evening"
start = "19:30"
screens = ["tomorrow"]
[[block]]
name = "morning"
start = "06:30"
screens = ["today"]
[[block]]
name = "daytime"
start = "09:00"
screens = ["art"]
`), known)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var names []string
	for _, b := range cfg.Blocks {
		names = append(names, b.Name)
	}
	if strings.Join(names, ",") != "morning,daytime,evening" {
		t.Errorf("order = %v", names)
	}
}

func TestSingleBlockAllowed(t *testing.T) {
	cfg, err := Parse([]byte(minimal), known)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(cfg.Blocks) != 1 {
		t.Errorf("got %d blocks", len(cfg.Blocks))
	}
}

func TestChoresUppercased(t *testing.T) {
	cfg, err := Parse([]byte(minimal+"\n[[chore]]\nname = \"trash out\"\nday = \"mon\"\n"), known)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := cfg.Chores[0].Name; got != "TRASH OUT" {
		t.Errorf("chore = %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	block := func(name, start, extra string) string {
		return "[[block]]\nname = \"" + name + "\"\nstart = \"" + start + "\"\nscreens = [\"today\"]\n" + extra
	}
	chore := func(name, day, extra string) string {
		return "[[chore]]\nname = \"" + name + "\"\nday = \"" + day + "\"\n" + extra
	}
	base := "timezone = \"UTC\"\n"
	tests := []struct {
		name, toml, want string
	}{
		{"unknown screen", base + "[[block]]\nname = \"x\"\nstart = \"08:00\"\nscreens = [\"weathr\"]\n", `unknown screen "weathr"`},
		{"bad start", base + block("x", "25:00", ""), `block "x": invalid start`},
		{"duplicate start", base + block("a", "08:00", "") + block("b", "08:00", ""), "duplicate start"},
		{"no blocks", base, "at least one block"},
		{"bad timezone", "timezone = \"Mars/Olympus\"\n" + block("x", "08:00", ""), "timezone"},
		{"bad units", base + "units = \"kelvin\"\n" + block("x", "08:00", ""), "units"},
		{"negative rotate", base + "[[block]]\nname = \"x\"\nstart = \"08:00\"\nrotate = \"-5m\"\nscreens = [\"today\"]\n", "rotate"},
		{"bad rotate", base + "[[block]]\nname = \"x\"\nstart = \"08:00\"\nrotate = \"often\"\nscreens = [\"today\"]\n", "rotate"},
		{"bad backoff", base + "manual_backoff = \"soon\"\n" + block("x", "08:00", ""), "manual_backoff"},
		{"negative backoff", base + "manual_backoff = \"-1h\"\n" + block("x", "08:00", ""), "manual_backoff"},
		{"long chore", base + block("x", "08:00", "") + chore("CLEAN THE ENTIRE GARAGE", "mon", ""), "longer than 15"},
		{"bad chore char", base + block("x", "08:00", "") + chore("50° WASH", "mon", ""), "unsupported character"},
		{"too many chores", base + block("x", "08:00", "") + chore("A", "mon", "") + chore("B", "mon", "") + chore("C", "mon", ""), "more than 2 chores"},
		{"unknown day", base + block("x", "08:00", "") + chore("A", "funday", ""), "unknown day"},
		{"no chore name", base + block("x", "08:00", "") + chore("", "mon", ""), "name"},
		{"every weeks without start", base + block("x", "08:00", "") + chore("A", "wed", "every_weeks = 2\n"), "starting"},
		{"bad starting date", base + block("x", "08:00", "") + chore("A", "wed", "every_weeks = 2\nstarting = \"12/09/2026\"\n"), "starting"},
		{"starting on wrong weekday", base + block("x", "08:00", "") + chore("A", "wed", "every_weeks = 2\nstarting = \"2026-12-10\"\n"), "not a wed"},
		{"zero every weeks", base + block("x", "08:00", "") + chore("A", "wed", "every_weeks = 0\n"), "every_weeks"},
		{"old chores table", base + block("x", "08:00", "") + "[chores]\nmon = [\"A\"]\n", `unknown setting "chores`},
		{"unknown block day", base + block("x", "08:00", "days = [\"mon\", \"funday\"]\n"), `unknown day "funday"`},
		{"empty block days", base + block("x", "08:00", "days = []\n"), "days is empty"},
		{"same start on a shared day", base + block("x", "08:00", "days = [\"mon\", \"sat\"]\n") + block("y", "08:00", "days = [\"sat\"]\n"), "duplicate start"},
		{"same start on an every-day block", base + block("x", "08:00", "") + block("y", "08:00", "days = [\"sat\"]\n"), "duplicate start"},
		{"unknown fallback", base + block("x", "08:00", "fallback = \"sunset\"\n"), `unknown fallback screen "sunset"`},
		{"unknown key", base + "colour = \"red\"\n" + block("x", "08:00", ""), `unknown setting "colour"`},
		{"old holiday section", base + block("x", "08:00", "") + "[[holiday]]\nname = \"x\"\ndate = \"01-01\"\n", `unknown setting "holiday`},
		{"empty screens", base + "[[block]]\nname = \"x\"\nstart = \"08:00\"\nscreens = []\n", "no screens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.toml), known)
			if err == nil {
				t.Fatalf("expected error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestParseBlockDays(t *testing.T) {
	data := "timezone = \"UTC\"\n" +
		"[[block]]\nname = \"daytime\"\nstart = \"10:00\"\nscreens = [\"today\"]\ndays = [\"mon\", \"tue\", \"wed\", \"thu\", \"fri\"]\n" +
		"[[block]]\nname = \"daytime\"\nstart = \"10:00\"\nrotate = \"1h\"\nscreens = [\"today\"]\ndays = [\"sat\", \"sun\"]\n" +
		"[[block]]\nname = \"evening\"\nstart = \"22:00\"\nscreens = [\"today\"]\n"
	cfg, err := Parse([]byte(data), known)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	weekday, weekend, evening := cfg.Blocks[0], cfg.Blocks[1], cfg.Blocks[2]
	if !weekday.RunsOn(time.Friday) || weekday.RunsOn(time.Saturday) {
		t.Errorf("weekday block days = %v", weekday.Days)
	}
	if !weekend.RunsOn(time.Sunday) || weekend.RunsOn(time.Monday) {
		t.Errorf("weekend block days = %v", weekend.Days)
	}
	for d := time.Sunday; d <= time.Saturday; d++ {
		if !evening.RunsOn(d) {
			t.Errorf("block without days should run on %v", d)
		}
	}
	if got := weekday.DayNames(); got != "mon,tue,wed,thu,fri" {
		t.Errorf("DayNames = %q", got)
	}
	if got := evening.DayNames(); got != "" {
		t.Errorf("DayNames for every day = %q, want empty", got)
	}
}
