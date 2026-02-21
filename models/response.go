package models

type Prayer struct {
	Code   int    `json:"code"`
	Status string `json:"status"`
	Data   struct {
		Times struct {
			Fajr     string `json:"Fajr"`
			Sunrise  string `json:"Sunrise"`
			Dhuhr    string `json:"Dhuhr"`
			Asr      string `json:"Asr"`
			Sunset   string `json:"Sunset"`
			Maghrib  string `json:"Maghrib"`
			Isha     string `json:"Isha"`
			Imsak    string `json:"Imsak"`
			Midnight string `json:"Midnight"`
		} `json:"times"`
		Date struct {
			Readable  string `json:"readable"`
			Timestamp string `json:"timestamp"`
		} `json:"date"`
		Qibla struct {
			Direction struct {
				Degrees   float64 `json:"degrees"`
				From      string  `json:"from"`
				Clockwise bool    `json:"clockwise"`
			} `json:"direction"`
		} `json:"qibla"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

type Fastime struct {
	Code   int    `json:"code"`
	Status string `json:"status"`
	Data   struct {
		Fasting []struct {
			Date          string `json:"date"`
			Hijri         string `json:"hijri"`
			HijriReadable string `json:"hijri_readable"`
			Time          struct {
				Sahur    string `json:"sahur"`
				Iftar    string `json:"iftar"`
				Duration string `json:"duration"`
			} `json:"time"`
		} `json:"fasting"`
		WhiteDays struct {
			Status string `json:"status"`
			Days   struct {
				Thirteenth string `json:"13th"`
				Fourteenth string `json:"14th"`
				Fifteenth  string `json:"15th"`
			} `json:"days"`
		} `json:"white_days"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

type Place struct {
	PlaceID     int     `json:"place_id"`
	OsmType     string  `json:"osm_type"`
	OsmID       int     `json:"osm_id"`
	Lat         string  `json:"lat"`
	Lon         string  `json:"lon"`
	DisplayName string  `json:"display_name"`
	Type        string  `json:"type"`
	Importance  float64 `json:"importance"`
	Address     struct {
		City        string `json:"city"`
		State       string `json:"state"`
		Country     string `json:"country"`
		CountryCode string `json:"country_code"`
	} `json:"address"`
}

type Result struct {
	City string `json:"city"`
	Name string `json:"name"`
	Date string `json:"date"`
	Fajr string `json:"fajr"`
	Dhuhur string `json:"dhuhur"`
	Asr string `json:"asr"`
	Maghrib string `json:"maghrib"`
	Isha string `json:"isha"`
	Imsak string `json:"imsak"`
}