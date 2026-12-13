package weather

import (
	"os"
	"testing"
	"time"
)

var nyc = mustLoad("America/New_York")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCondition(t *testing.T) {
	tests := map[int]string{
		0: "SUNNY", 1: "SUNNY", 2: "CLOUDY", 3: "CLOUDY", 45: "FOG", 48: "FOG",
		51: "RAIN", 63: "RAIN", 67: "RAIN", 80: "RAIN", 81: "RAIN", 82: "RAIN",
		71: "SNOW", 73: "SNOW", 77: "SNOW", 85: "SNOW", 86: "SNOW",
		95: "STORM", 99: "STORM", 999: "CLOUDY",
	}
	for code, want := range tests {
		if got := Condition(code); got != want {
			t.Errorf("Condition(%d) = %q, want %q", code, got, want)
		}
	}
}

func TestParseForecast(t *testing.T) {
	days, err := ParseForecast(readFixture(t, "forecast.json"), nyc)
	if err != nil {
		t.Fatalf("ParseForecast: %v", err)
	}
	if len(days) != 2 {
		t.Fatalf("got %d days", len(days))
	}
	d := days[0]
	if !d.Date.Equal(time.Date(2026, 12, 6, 0, 0, 0, 0, nyc)) || d.Date.Location() != nyc {
		t.Errorf("Date = %v", d.Date)
	}
	if d.Code != 63 || d.High != 53.2 || d.Low != 39.8 || d.PrecipMax != 48 || d.UVMax != 1.30 {
		t.Errorf("day 0 = %+v", d)
	}
	if !d.Sunset.Equal(time.Date(2026, 12, 6, 16, 28, 0, 0, nyc)) {
		t.Errorf("Sunset = %v", d.Sunset)
	}
	if days[1].PrecipMax != 100 {
		t.Errorf("day 1 precip = %d", days[1].PrecipMax)
	}
}

func TestParseForecastNulls(t *testing.T) {
	days, err := ParseForecast(readFixture(t, "forecast_nulls.json"), nyc)
	if err != nil {
		t.Fatalf("ParseForecast: %v", err)
	}
	if days[0].PrecipMax != -1 || days[0].UVMax != -1 {
		t.Errorf("day 0 = %+v, want unknowns as -1", days[0])
	}
	if days[1].PrecipMax != 40 || days[1].UVMax != 2.1 {
		t.Errorf("day 1 = %+v", days[1])
	}
}

func TestParseForecastOneDay(t *testing.T) {
	body := `{"daily":{"time":["2026-12-06"],"weather_code":[0],"temperature_2m_max":[50],"temperature_2m_min":[40],"precipitation_probability_max":[0],"uv_index_max":[1],"sunset":["2026-12-06T16:28"]}}`
	days, err := ParseForecast([]byte(body), nyc)
	if err != nil {
		t.Fatalf("ParseForecast: %v", err)
	}
	if len(days) != 1 {
		t.Fatalf("got %d days", len(days))
	}
	r := Report{Days: days}
	if _, ok := r.Day(time.Date(2026, 12, 7, 0, 0, 0, 0, nyc)); ok {
		t.Error("Day(tomorrow) should not be found")
	}
	if _, ok := r.Day(time.Date(2026, 12, 6, 15, 0, 0, 0, nyc)); !ok {
		t.Error("Day(today, mid-afternoon) should be found")
	}
}

func TestParseForecastMalformed(t *testing.T) {
	tests := map[string]string{
		"mismatched lengths": `{"daily":{"time":["2026-12-06","2026-12-07"],"weather_code":[0],"temperature_2m_max":[50,51],"temperature_2m_min":[40,41],"precipitation_probability_max":[0,0],"uv_index_max":[1,1],"sunset":["2026-12-06T16:28","2026-12-07T16:28"]}}`,
		"bad date":           `{"daily":{"time":["yesterday"],"weather_code":[0],"temperature_2m_max":[50],"temperature_2m_min":[40],"precipitation_probability_max":[0],"uv_index_max":[1],"sunset":["2026-12-06T16:28"]}}`,
		"null temperature":   `{"daily":{"time":["2026-12-06"],"weather_code":[0],"temperature_2m_max":[null],"temperature_2m_min":[40],"precipitation_probability_max":[0],"uv_index_max":[1],"sunset":["2026-12-06T16:28"]}}`,
		"not json":           `nope`,
	}
	for name, body := range tests {
		if _, err := ParseForecast([]byte(body), nyc); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestParseAir(t *testing.T) {
	aqi, err := ParseAir(readFixture(t, "air.json"))
	if err != nil || aqi != 43 {
		t.Errorf("ParseAir = %d, %v", aqi, err)
	}
	aqi, err = ParseAir([]byte(`{"current":{"us_aqi":null}}`))
	if err != nil || aqi != -1 {
		t.Errorf("ParseAir(null) = %d, %v", aqi, err)
	}
}

func TestParseHourly(t *testing.T) {
	hours, err := ParseHourly(readFixture(t, "forecast.json"), nyc)
	if err != nil {
		t.Fatalf("ParseHourly: %v", err)
	}
	want := []Hour{
		{Time: time.Date(2026, 12, 6, 20, 0, 0, 0, nyc), Code: 3, PrecipProb: 10, Wind: 9.5},
		{Time: time.Date(2026, 12, 6, 21, 0, 0, 0, nyc), Code: 61, PrecipProb: -1, Wind: -1},
		{Time: time.Date(2026, 12, 6, 22, 0, 0, 0, nyc), Code: -1, PrecipProb: 65, Wind: 21.4},
	}
	if len(hours) != len(want) {
		t.Fatalf("got %d hours, want %d", len(hours), len(want))
	}
	for i := range want {
		if !hours[i].Time.Equal(want[i].Time) || hours[i].Code != want[i].Code ||
			hours[i].PrecipProb != want[i].PrecipProb || hours[i].Wind != want[i].Wind {
			t.Errorf("hour %d = %+v, want %+v", i, hours[i], want[i])
		}
	}
}

// Hourly data only adds detail, so a response without it is not an error.
func TestParseHourlyMissing(t *testing.T) {
	hours, err := ParseHourly([]byte(`{"daily":{}}`), nyc)
	if err != nil || len(hours) != 0 {
		t.Errorf("got %v, %v; want no hours and no error", hours, err)
	}
}

func TestParseHourlyMalformed(t *testing.T) {
	tests := map[string]string{
		"mismatched lengths": `{"hourly":{"time":["2026-12-05T20:00","2026-12-05T21:00"],"precipitation_probability":[1],"weather_code":[1,1],"wind_speed_10m":[1,1]}}`,
		"bad time":           `{"hourly":{"time":["tonight"],"precipitation_probability":[1],"weather_code":[1],"wind_speed_10m":[1]}}`,
		"not json":           `nope`,
	}
	for name, body := range tests {
		if _, err := ParseHourly([]byte(body), nyc); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
