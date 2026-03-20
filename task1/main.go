package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// канал задач
var taskQueue chan Task

// обработчик задач
func worker(tasks <-chan Task) {
	for task := range tasks {
		// здесь происходит обработка задачи
		log.Printf("Processing task: %+v\n", task)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var task Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// кладём задачу в канал
	taskQueue <- task

	// сразу отвечаем клиенту (асинхронно)
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("task queued"))
}

func main() {
	// создаём канал с буфером
	taskQueue = make(chan Task, 100)

	// запускаем worker
	go worker(taskQueue)

	http.HandleFunc("/task", taskHandler)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}