package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/lib/pq"
	"log"
	"net/http"
)

const (
	VERSION = 0.1
	dbHost  = "localhost"
	dbUser  = "root"
	dbPass  = "task123"
	dbName  = "postgres"
	dbPort  = 5432
)

type App struct {
	DB *sql.DB
}

type PageInformation struct {
	Version float32 `json:"version"`
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	info := PageInformation{
		Version: VERSION,
	}
	info_json, err := json.Marshal(info)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Serialization error: %v", err)
	} else {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(info_json))
	}
}

func main() {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPass, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if db.Ping() == nil {
		log.Println("Successful connect to Postgresql!")
	} else {
		log.Fatal(err)
	}

	app := &App{
		DB: db,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello")
	})
	http.HandleFunc("/health", Health)
	http.HandleFunc("/get", app.GetTasks)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error server start:", err)
	}
}
