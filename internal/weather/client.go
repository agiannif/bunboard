package weather

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const hourlyFields = "precipitation_probability,weather_code,wind_speed_10m"

const dailyFields = "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,uv_index_max,sunset"

// Client talks to Open-Meteo's free forecast and air-quality APIs. Neither
// needs a key.
type Client struct {
	HTTP        *http.Client
	ForecastURL string
	AirURL      string
}

func NewClient() *Client {
	return &Client{
		HTTP:        &http.Client{Timeout: 10 * time.Second},
		ForecastURL: "https://api.open-meteo.com/v1/forecast",
		AirURL:      "https://air-quality-api.open-meteo.com/v1/air-quality",
	}
}

// Fetch gets today's and tomorrow's forecast plus current air quality. A
// forecast failure is an error; an air-quality failure just leaves AQI
// unknown, since the forecast is what most screens need.
func (c *Client) Fetch(ctx context.Context, lat, lon float64, units string, tz *time.Location) (Report, error) {
	forecastQuery := locationQuery(lat, lon, tz)
	forecastQuery.Set("daily", dailyFields)
	forecastQuery.Set("temperature_unit", units)
	forecastQuery.Set("forecast_days", "2")
	forecastQuery.Set("hourly", hourlyFields)
	forecastQuery.Set("wind_speed_unit", "kn")

	body, err := c.get(ctx, c.ForecastURL, forecastQuery)
	if err != nil {
		return Report{}, fmt.Errorf("forecast: %w", err)
	}
	days, err := ParseForecast(body, tz)
	if err != nil {
		return Report{}, err
	}

	hours, err := ParseHourly(body, tz)
	if err != nil {
		return Report{}, err
	}

	report := Report{Days: days, Hours: hours, AQI: -1}
	airQuery := locationQuery(lat, lon, tz)
	airQuery.Set("current", "us_aqi")
	if body, err := c.get(ctx, c.AirURL, airQuery); err == nil {
		if aqi, err := ParseAir(body); err == nil {
			report.AQI = aqi
		}
	}
	return report, nil
}

func locationQuery(lat, lon float64, tz *time.Location) url.Values {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("timezone", tz.String())
	return q
}

func (c *Client) get(ctx context.Context, base string, q url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, nil
}
