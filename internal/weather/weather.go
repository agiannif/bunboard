// Package weather fetches and parses daily forecasts and air quality from
// Open-Meteo.
package weather

import (
	"encoding/json"
	"fmt"
	"time"
)

// Day is one day of forecast. Unknown optional values are -1 (or a zero
// Sunset), since Open-Meteo returns null when it has no data.
type Day struct {
	Date      time.Time // midnight in the config timezone
	Code      int       // WMO weather code
	High, Low float64
	PrecipMax int     // max precipitation probability, percent; -1 = unknown
	UVMax     float64 // -1 = unknown
	Sunset    time.Time
}

// Hour is one hour of forecast. Unknown values are -1.
type Hour struct {
	Time       time.Time // start of the hour, in the config timezone
	Code       int       // WMO weather code
	PrecipProb int       // precipitation probability, percent
	Wind       float64   // sustained wind speed at 10m, knots
}

// Report is everything the screens need from the weather services.
type Report struct {
	Days  []Day
	Hours []Hour
	AQI   int // current US AQI; -1 = unknown
}

// Day returns the forecast for the calendar date of date.
func (r Report) Day(date time.Time) (Day, bool) {
	y, m, d := date.Date()
	for _, day := range r.Days {
		dy, dm, dd := day.Date.Date()
		if dy == y && dm == m && dd == d {
			return day, true
		}
	}
	return Day{}, false
}

// Condition turns a WMO weather code into a short word for the board.
func Condition(code int) string {
	switch {
	case code == 0 || code == 1:
		return "SUNNY"
	case code == 45 || code == 48:
		return "FOG"
	case code >= 51 && code <= 67, code >= 80 && code <= 82:
		return "RAIN"
	case code >= 71 && code <= 77, code == 85 || code == 86:
		return "SNOW"
	case code >= 95 && code <= 99:
		return "STORM"
	default:
		return "CLOUDY"
	}
}

type forecastResponse struct {
	Daily struct {
		Time      []string   `json:"time"`
		Code      []*int     `json:"weather_code"`
		High      []*float64 `json:"temperature_2m_max"`
		Low       []*float64 `json:"temperature_2m_min"`
		PrecipMax []*int     `json:"precipitation_probability_max"`
		UVMax     []*float64 `json:"uv_index_max"`
		Sunset    []*string  `json:"sunset"`
	} `json:"daily"`
}

// ParseForecast parses an Open-Meteo daily forecast response. Dates and
// times are interpreted in tz, which must match the timezone requested.
func ParseForecast(body []byte, tz *time.Location) ([]Day, error) {
	var resp forecastResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse forecast: %w", err)
	}
	d := resp.Daily
	n := len(d.Time)
	for name, l := range map[string]int{
		"weather_code": len(d.Code), "temperature_2m_max": len(d.High),
		"temperature_2m_min": len(d.Low), "precipitation_probability_max": len(d.PrecipMax),
		"uv_index_max": len(d.UVMax), "sunset": len(d.Sunset),
	} {
		if l != n {
			return nil, fmt.Errorf("parse forecast: %s has %d values for %d days", name, l, n)
		}
	}

	days := make([]Day, 0, n)
	for i := range n {
		date, err := time.ParseInLocation("2006-01-02", d.Time[i], tz)
		if err != nil {
			return nil, fmt.Errorf("parse forecast: day %d: %w", i, err)
		}
		if d.Code[i] == nil || d.High[i] == nil || d.Low[i] == nil {
			return nil, fmt.Errorf("parse forecast: %s is missing weather code or temperatures", d.Time[i])
		}
		day := Day{
			Date:      date,
			Code:      *d.Code[i],
			High:      *d.High[i],
			Low:       *d.Low[i],
			PrecipMax: -1,
			UVMax:     -1,
		}
		if d.PrecipMax[i] != nil {
			day.PrecipMax = *d.PrecipMax[i]
		}
		if d.UVMax[i] != nil {
			day.UVMax = *d.UVMax[i]
		}
		if d.Sunset[i] != nil {
			sunset, err := time.ParseInLocation("2006-01-02T15:04", *d.Sunset[i], tz)
			if err != nil {
				return nil, fmt.Errorf("parse forecast: sunset %q: %w", *d.Sunset[i], err)
			}
			day.Sunset = sunset
		}
		days = append(days, day)
	}
	return days, nil
}

// ParseHourly parses the hourly part of an Open-Meteo forecast response.
// A response without hourly data yields no hours, since hourly detail is
// optional for every screen.
func ParseHourly(body []byte, tz *time.Location) ([]Hour, error) {
	var resp struct {
		Hourly struct {
			Time       []string   `json:"time"`
			PrecipProb []*int     `json:"precipitation_probability"`
			Code       []*int     `json:"weather_code"`
			Wind       []*float64 `json:"wind_speed_10m"`
		} `json:"hourly"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse hourly forecast: %w", err)
	}
	h := resp.Hourly
	n := len(h.Time)
	if len(h.PrecipProb) != n || len(h.Code) != n || len(h.Wind) != n {
		return nil, fmt.Errorf("parse hourly forecast: fields don't all have %d values", n)
	}

	hours := make([]Hour, 0, n)
	for i := range n {
		t, err := time.ParseInLocation("2006-01-02T15:04", h.Time[i], tz)
		if err != nil {
			return nil, fmt.Errorf("parse hourly forecast: hour %d: %w", i, err)
		}
		hour := Hour{Time: t, Code: -1, PrecipProb: -1, Wind: -1}
		if h.Code[i] != nil {
			hour.Code = *h.Code[i]
		}
		if h.PrecipProb[i] != nil {
			hour.PrecipProb = *h.PrecipProb[i]
		}
		if h.Wind[i] != nil {
			hour.Wind = *h.Wind[i]
		}
		hours = append(hours, hour)
	}
	return hours, nil
}

// ParseAir parses an Open-Meteo air-quality response, returning -1 when the
// AQI is unknown.
func ParseAir(body []byte) (int, error) {
	var resp struct {
		Current struct {
			USAQI *int `json:"us_aqi"`
		} `json:"current"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return -1, fmt.Errorf("parse air quality: %w", err)
	}
	if resp.Current.USAQI == nil {
		return -1, nil
	}
	return *resp.Current.USAQI, nil
}
