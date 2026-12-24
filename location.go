package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"malawy-qraan/internal/geo"
)

type LocInfo struct {
	City     string  `json:"city"`
	Country  string  `json:"country"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	Timezone string  `json:"timezone"`
	Method   string  `json:"method"` // method used by the nearest known city's country
}

func getJSON(url string, v any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "malawy-qraan")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("الحالة %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func distKm(lat1, lon1, lat2, lon2 float64) float64 {
	r := math.Pi / 180
	a := math.Sin((lat2-lat1)*r/2)
	b := math.Sin((lon2-lon1)*r/2)
	h := a*a + math.Cos(lat1*r)*math.Cos(lat2*r)*b*b
	return 12742 * math.Asin(math.Sqrt(h))
}

// DetectLocation finds an approximate location from your IP address. It sends your IP to a
// public geolocation service, and only when you press the button. Nothing is saved until you save.
func (a *App) DetectLocation() (LocInfo, error) {
	var li LocInfo
	var r1 struct {
		City     string  `json:"city"`
		Country  string  `json:"country_name"`
		Lat      float64 `json:"latitude"`
		Lon      float64 `json:"longitude"`
		Timezone string  `json:"timezone"`
		Error    bool    `json:"error"`
	}
	if err := getJSON("https://ipapi.co/json/", &r1); err == nil && !r1.Error && (r1.Lat != 0 || r1.Lon != 0) {
		li = LocInfo{City: r1.City, Country: r1.Country, Lat: r1.Lat, Lon: r1.Lon, Timezone: r1.Timezone}
	} else {
		var r2 struct {
			Success  bool    `json:"success"`
			City     string  `json:"city"`
			Country  string  `json:"country"`
			Lat      float64 `json:"latitude"`
			Lon      float64 `json:"longitude"`
			Timezone struct {
				ID string `json:"id"`
			} `json:"timezone"`
		}
		if err := getJSON("https://ipwho.is/", &r2); err != nil || !r2.Success {
			return LocInfo{}, fmt.Errorf("تعذّر تحديد الموقع تلقائيًا. اختر مدينتك أو أدخل الإحداثيات يدويًا")
		}
		li = LocInfo{City: r2.City, Country: r2.Country, Lat: r2.Lat, Lon: r2.Lon, Timezone: r2.Timezone.ID}
	}
	best := 1e9
	li.Method = "mwl"
	for _, c := range geo.Cities {
		if d := distKm(li.Lat, li.Lon, c.Lat, c.Lon); d < best {
			best, li.Method = d, c.Method
		}
	}
	if best > 1500 {
		li.Method = "mwl" // far from every known city: use the general method
	}
	return li, nil
}
