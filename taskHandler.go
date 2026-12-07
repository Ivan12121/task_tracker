package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}

func (db *App) GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var title string
	if err := db.DB.QueryRow("SELECT title from tasks WHERE id = 2").Scan(&title); err != nil {
		log.Println("error")
	}

	log.Println(title)
	task_json, err := json.Marshal(title)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Serialization error: %v", err)
	}
	w.Write([]byte(task_json))
}
