package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// 3. Улучшенная проверка: handler не блокируется
func TestHandlerNonBlockingWithWaitGroup(t *testing.T) {
	taskQueue = make(chan Task, 1)

	// занимаем канал, чтобы отправка блокировалась при синхронной реализации
	taskQueue <- Task{ID: 0, Name: "blocker"}

	var wg sync.WaitGroup
	wg.Add(1)

	task := Task{ID: 1, Name: "test"}

	body, _ := json.Marshal(task)

	req := httptest.NewRequest(http.MethodPost, "/task", bytes.NewReader(body))
	w := httptest.NewRecorder()

	start := time.Now()

	// запускаем handler в отдельной goroutine
	go func() {
		defer wg.Done()
		taskHandler(w, req)
	}()

	// ждём ограниченное время
	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// handler завершился
	case <-time.After(100 * time.Millisecond):
		t.Fatal("handler is blocking (timeout exceeded)")
	}

	duration := time.Since(start)

	// дополнительная проверка: handler должен завершиться быстро
	if duration > 200*time.Millisecond {
		t.Fatalf("handler took too long: %v", duration)
	}

	resp := w.Result()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d", resp.StatusCode)
	}
}