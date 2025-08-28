package amadeus

import (
	"bytes"
	"encoding/json"
	"flight-service/models"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

// Structs to parse Amadeus API response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
}

type FlightOffer struct {
	ID    string `json:"id"`
	Price struct {
		Total string `json:"total"`
	} `json:"price"`
	Itineraries []struct {
		Segments []struct {
			CarrierCode string `json:"carrierCode"`
			Number      string `json:"number"`
			Departure   struct {
				IataCode string `json:"iataCode"`
				At       string `json:"at"`
			} `json:"departure"`
			Arrival struct {
				IataCode string `json:"iataCode"`
				At       string `json:"at"`
			} `json:"arrival"`
		} `json:"segments"`
	} `json:"itineraries"`
}

type FlightData struct {
	Data []FlightOffer `json:"data"`
}

// GetFlightsDynamic fetches flights for given origin/destination
func GetFlightsDynamic(origin, destination string) []models.Flight {
	clientID := os.Getenv("AMADEUS_API_KEY")
	clientSecret := os.Getenv("AMADEUS_API_SECRET")

	token := getAccessToken(clientID, clientSecret)

	url := fmt.Sprintf("https://test.api.amadeus.com/v2/shopping/flight-offers?originLocationCode=%s&destinationLocationCode=%s&departureDate=2025-09-01&adults=1&max=5", origin, destination)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	var flightData FlightData
	json.Unmarshal(body, &flightData)

	var flights []models.Flight
	for _, f := range flightData.Data {
		price := 0.0
		fmt.Sscanf(f.Price.Total, "%f", &price)

		segment := f.Itineraries[0].Segments[0]

		flights = append(flights, models.Flight{
			ID:            f.ID,
			Airline:       segment.CarrierCode,
			FlightNumber:  segment.Number,
			Origin:        segment.Departure.IataCode,
			Destination:   segment.Arrival.IataCode,
			DepartureTime: segment.Departure.At,
			ArrivalTime:   segment.Arrival.At,
			Price:         price,
		})
	}

	return flights
}

// Helper: Get access token
func getAccessToken(clientID, clientSecret string) string {
	url := "https://test.api.amadeus.com/v1/security/oauth2/token"
	data := []byte("grant_type=client_credentials&client_id=" + clientID + "&client_secret=" + clientSecret)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(data))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	var token TokenResponse
	json.Unmarshal(body, &token)
	return token.AccessToken
}
