package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func fixtureServer(t *testing.T, airStatus int) (*httptest.Server, *url.Values) {
	t.Helper()
	var forecastQuery url.Values
	forecast := readFixture(t, "forecast.json")
	air := readFixture(t, "air.json")
	mux := http.NewServeMux()
	mux.HandleFunc("/forecast", func(w http.ResponseWriter, r *http.Request) {
		forecastQuery = r.URL.Query()
		w.Write(forecast)
	})
	mux.HandleFunc("/air", func(w http.ResponseWriter, r *http.Request) {
		if airStatus != http.StatusOK {
			http.Error(w, "down", airStatus)
			return
		}
		w.Write(air)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &forecastQuery
}

func testClient(srv *httptest.Server) *Client {
	c := NewClient()
	c.ForecastURL = srv.URL + "/forecast"
	c.AirURL = srv.URL + "/air"
	return c
}

func TestClientFetch(t *testing.T) {
	srv, q := fixtureServer(t, http.StatusOK)
	r, err := testClient(srv).Fetch(context.Background(), 40.71, -74.01, "celsius", nyc)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(r.Days) != 2 || len(r.Hours) != 3 || r.AQI != 43 {
		t.Errorf("report = %+v", r)
	}
	want := map[string]string{
		"hourly":           "precipitation_probability,weather_code,wind_speed_10m",
		"wind_speed_unit":  "kn",
		"latitude":         "40.71",
		"longitude":        "-74.01",
		"daily":            "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,uv_index_max,sunset",
		"temperature_unit": "celsius",
		"timezone":         "America/New_York",
		"forecast_days":    "2",
	}
	for k, v := range want {
		if got := q.Get(k); got != v {
			t.Errorf("query %s = %q, want %q", k, got, v)
		}
	}
}

func TestClientAirFailureIsSoft(t *testing.T) {
	srv, _ := fixtureServer(t, http.StatusInternalServerError)
	r, err := testClient(srv).Fetch(context.Background(), 40.71, -74.01, "fahrenheit", nyc)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if r.AQI != -1 || len(r.Days) != 2 {
		t.Errorf("report = %+v", r)
	}
}

func TestClientForecastFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer srv.Close()
	if _, err := testClient(srv).Fetch(context.Background(), 1, 2, "fahrenheit", nyc); err == nil {
		t.Error("expected error when forecast fails")
	}
}
