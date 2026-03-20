package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// helper для создания тестовой задачи
func createTask() Task {
	return Task{
		ID:   1,
		Name: "test task",
	}
}

// 1. Проверка: задача попадает в канал
func TestTaskEnqueued(t *testing.T) {
	taskQueue = make(chan Task, 1)

	task := createTask()

	taskQueue <- task

	select {
	case received := <-taskQueue:
		if received.ID != task.ID || received.Name != task.Name {
			t.Fatalf("task mismatch")
		}
	default:
		t.Fatalf("task was not enqueued")
	}
}

// 2. Проверка: worker обрабатывает задачу
func TestWorkerProcessesTask(t *testing.T) {
	taskQueue = make(chan Task, 1)

	done := make(chan bool, 1)

	// переопределим processTask через "перехват" логики
	originalProcess := processTask
	defer func() { processTask = originalProcess }()

	processTask = func(task Task) error {
		if task.Name == "" {
			t.Errorf("unexpected empty task")
		}
		done <- true
		return nil
	}

	go worker(taskQueue)

	task := createTask()
	taskQueue <- task

	select {
	case <-done:
		// ok
	case <-time.After(1 * time.Second):
		t.Fatal("task was not processed")
	}

	close(taskQueue)
}

// 3. Проверка: handler не блокируется
func TestHandlerNonBlocking(t *testing.T) {
	taskQueue = make(chan Task, 1)

	// блокируем обработку, чтобы канал быстро заполнился
	go func() {
		for range taskQueue {
			time.Sleep(100 * time.Millisecond)
		}
	}()

	task := createTask()
	body, _ := json.Marshal(task)

	req := httptest.NewRequest(http.MethodPost, "/task", bytes.NewReader(body))
	w := httptest.NewRecorder()

	start := time.Now()
	taskHandler(w, req)
	duration := time.Since(start)

	if duration > 100*time.Millisecond {
		t.Fatalf("handler is blocking")
	}

	resp := w.Result()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d", resp.StatusCode)
	}
}