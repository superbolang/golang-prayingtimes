package handler

import (
	"encoding/json"
	"fmt"
	"golang-webprayer/models"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

func Config() (apiKeyGeo, apiKeyPrayer, method, school, calendar string) {
	// Load godotenv
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v\n", err)
		return
	}

	// API configuration
	apiKeyGeo = os.Getenv("GEO_API_KEY")
	apiKeyPrayer = os.Getenv("API_KEY")
	method = "3"
	school = "2"
	calendar = "MATHEMATICAL"
	return
}

func LoadGeo(city, apikey string) (lat, lon, name string) {
	placeURL := "https://geocode.maps.co/search"
	fullURL := placeURL + "?q=" + city + "&api_key=" + apikey

	// Make http request
	resp, err := http.Get(fullURL)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}

	// Check http status
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("HTTP Error code: %d\n", resp.StatusCode)
		fmt.Printf("Response: %s\n", string(body))
		return
	}

	// Parse JSON response
	var response []models.Place
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}
	return response[0].Lat, response[0].Lon, response[0].DisplayName
}

func LoadPrayer(apikey, lat, lon, method, school, calendar string) (date, fajr, dhuhur, asr, maghrib, isha, imsak string) {
	baseURL := "https://islamicapi.com/api/v1/prayer-time/"
	params := url.Values{}
	params.Add("lat", lat)
	params.Add("lon", lon)
	params.Add("method", method)
	params.Add("school", school)
	params.Add("calendar", calendar)
	params.Add("api_key", apikey)

	fullURLPrayer := baseURL + "?" + params.Encode()

	// Make http request
	resp, err := http.Get(fullURLPrayer)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}

	// Check http status
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("HTTP Error: %d\n", resp.StatusCode)
		fmt.Printf("Response: %s\n", string(body))
		return
	}

	// Parse JSON response
	var response models.Prayer
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}

	// Handle response
	if response.Status == "success" {
		times := response.Data.Times
		return response.Data.Date.Readable, times.Fajr, times.Dhuhr, times.Asr, times.Maghrib, times.Isha, times.Imsak
	} else {
		fmt.Printf("API Error: %s\n", response.Message)
	}

	return
}
