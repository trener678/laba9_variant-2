package main

import (
	"context"
	"encoding/json"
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

// worker завершится при закрытии канала
func worker(tasks <-chan Task) {
	for task := range tasks {
		log.Printf("Processing task: %+v\n", task)
	}
	log.Println("Worker stopped")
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

	// отправка в очередь
	select {
	case taskQueue <- task:
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("task queued"))
	default:
		http.Error(w, "queue is full", http.StatusServiceUnavailable)
	}
}

func main() {
	taskQueue = make(chan Task, 100)

	// root context для отмены
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// запуск worker
	go worker(taskQueue)

	server := &http.Server{
		Addr: ":8080",
	}

	http.HandleFunc("/task", taskHandler)

	// канал для сигналов ОС
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// запуск сервера в отдельной горутине
	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// ожидаем сигнал завершения
	<-stop
	log.Println("Shutting down server...")

	// контекст с таймаутом для graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 5*time.Second)
	defer shutdownCancel()

	// останавливаем HTTP сервер
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	// закрываем канал задач → worker завершится
	close(taskQueue)

	log.Println("Server stopped gracefully")
}