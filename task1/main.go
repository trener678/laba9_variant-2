package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var taskQueue chan Task

// имитация обработки задачи с возможной ошибкой
func processTask(task Task) error {
	if task.Name == "" {
		return errors.New("task name is empty")
	}

	// здесь могла бы быть реальная логика
	log.Printf("Processed task: %+v\n", task)
	return nil
}

func worker(tasks <-chan Task) {
	log.Println("Worker started")

	for {
		task, ok := <-tasks
		if !ok {
			log.Println("Channel closed, worker stopping")
			return
		}

		func(t Task) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered from panic while processing task %+v: %v\n", t, r)
				}
			}()

			if err := processTask(t); err != nil {
				log.Printf("Error processing task %+v: %v\n", t, err)
			}
		}(task)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var task Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		log.Printf("Failed to decode request: %v\n", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	select {
	case taskQueue <- task:
		log.Printf("Task queued: %+v\n", task)
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("task queued"))
	default:
		log.Println("Queue is full, rejecting task")
		http.Error(w, "queue is full", http.StatusServiceUnavailable)
	}
}

func main() {
	taskQueue = make(chan Task, 100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// запуск worker
	go worker(taskQueue)

	server := &http.Server{
		Addr: ":8080",
	}

	http.HandleFunc("/task", taskHandler)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutdown signal received")

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	close(taskQueue)

	log.Println("Waiting for worker to finish...")
	time.Sleep(1 * time.Second) // даём worker завершиться (упрощённо)

	log.Println("Application stopped gracefully")
}