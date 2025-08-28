package api

import (
	"encoding/json"
	"flight-service/amadeus"
	"flight-service/db"
	"flight-service/models"
	"net/http"
)

// FetchAndSaveFlightsDynamic fetches flights for given origin/destination and saves them to DB
func FetchAndSaveFlightsDynamic(origin, destination string) []models.Flight {
	flights := amadeus.GetFlightsDynamic(origin, destination)
	db.SaveFlights(flights)
	return flights
}

// getLowestFare finds the cheapest flight in a list
func getLowestFare(flights []models.Flight) models.Flight {
	lowest := flights[0]
	for _, f := range flights {
		if f.Price < lowest.Price {
			lowest = f
		}
	}
	return lowest
}

// FlightsHandlerDynamic handles GET /flights?from=XXX&to=YYY
func FlightsHandlerDynamic(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	if from == "" || to == "" {
		http.Error(w, "Please provide 'from' and 'to' query parameters", http.StatusBadRequest)
		return
	}

	flights := FetchAndSaveFlightsDynamic(from, to)
	lowest := getLowestFare(flights)

	response := map[string]interface{}{
		"flights": flights,
		"lowest":  lowest,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
