package handler

import (
	"golang-webprayer/models"
	"html/template"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseGlob("./templates/*.gohtml")
	if err != nil {
		panic(err)
	}
	t.ExecuteTemplate(w, "index.gohtml", map[string]any{})
}

func Search(w http.ResponseWriter, r *http.Request) {
	// Load config
	apiKeyGeo, apiKeyPrayer, method, school, calendar := Config()

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		panic(err)
	}

	// Extract data from the form
	city := r.FormValue("city")
	if city == "" {
		city = "Surabaya"
	}

	// Find lat & lon
	lat, lon, name := LoadGeo(city, apiKeyGeo)

	// Find prayer variable
	date, fajr, dhuhur, asr, maghrib, isha, imsak := LoadPrayer(apiKeyPrayer, lat, lon, method, school, calendar)

	result := models.Result{
		City:    city,
		Name:    name,
		Date:    date,
		Fajr:    fajr,
		Dhuhur:  dhuhur,
		Asr:     asr,
		Maghrib: maghrib,
		Isha:    isha,
		Imsak:   imsak,
	}

	t, err := template.ParseGlob("./templates/*.gohtml")
	if err != nil {
		panic(err)
	}
	t.ExecuteTemplate(w, "index.gohtml", map[string]any{
		"Result": result,
	})
}
