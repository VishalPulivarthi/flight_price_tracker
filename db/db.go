package db

import (
	"database/sql"
	"flight-service/models"
	"log"
	"path/filepath"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

var DB *sql.DB

func InitDB() {
	dbPath, _ := filepath.Abs("flights.db") // absolute path
	var err error
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	// Drop old table during dev to avoid "no column named origin" errors
	_, _ = DB.Exec("DROP TABLE IF EXISTS flights;")

	createTable := `
	CREATE TABLE IF NOT EXISTS flights (
		id TEXT PRIMARY KEY,
		airline TEXT,
		flight_number TEXT,
		origin TEXT,
		destination TEXT,
		departure_time TEXT,
		arrival_time TEXT,
		price REAL
	);`
	_, err = DB.Exec(createTable)
	if err != nil {
		log.Fatal(err)
	}
}

func SaveFlights(flights []models.Flight) {
	for _, f := range flights {
		_, err := DB.Exec(`
			INSERT OR REPLACE INTO flights (id, airline, flight_number, origin, destination, departure_time, arrival_time, price)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			f.ID, f.Airline, f.FlightNumber, f.Origin, f.Destination, f.DepartureTime, f.ArrivalTime, f.Price,
		)
		if err != nil {
			log.Println("Error saving flight:", err)
		}
	}
}

func GetAllFlights() []models.Flight {
	rows, err := DB.Query("SELECT id, airline, flight_number, origin, destination, departure_time, arrival_time, price FROM flights")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var flights []models.Flight
	for rows.Next() {
		var f models.Flight
		rows.Scan(&f.ID, &f.Airline, &f.FlightNumber, &f.Origin, &f.Destination, &f.DepartureTime, &f.ArrivalTime, &f.Price)
		flights = append(flights, f)
	}
	return flights
}

func GetLowestFare() models.Flight {
	row := DB.QueryRow("SELECT id, airline, flight_number, origin, destination, departure_time, arrival_time, price FROM flights ORDER BY price ASC LIMIT 1")
	var f models.Flight
	row.Scan(&f.ID, &f.Airline, &f.FlightNumber, &f.Origin, &f.Destination, &f.DepartureTime, &f.ArrivalTime, &f.Price)
	return f
}
