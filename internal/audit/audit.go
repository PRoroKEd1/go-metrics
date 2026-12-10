package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

// описывает структуру события аудита при обновлении метрик.
// generate:reset
type Event struct {
	Timestamp int64    `json:"ts"`
	Metrics   []string `json:"metrics"`
	IPAddress string   `json:"ip_address"`
}

// определяет интерфейс приёмника (наблюдателя) событий аудита.
type Observer interface {
	Notify(event Event) error
}

// управляет списком наблюдателей и рассылает им события аудита.
type Auditor struct {
	observers []Observer
}

// создает и возвращает новый экземпляр Auditor.
func NewAuditor() *Auditor {
	return &Auditor{
		observers: make([]Observer, 0),
	}
}

// Register регистрирует нового наблюдателя в списке рассылки аудита.
func (a *Auditor) Register(o Observer) {
	a.observers = append(a.observers, o)
}

// формирует событие аудита и отправляет его всем зарегистрированным наблюдателям.
func (a *Auditor) NotifyAll(metrics []string, remoteAddr string) {
	if len(a.observers) == 0 || len(metrics) == 0 {
		return
	}

	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		ip = remoteAddr
	}

	event := Event{
		Timestamp: time.Now().Unix(),
		Metrics:   metrics,
		IPAddress: ip,
	}

	for _, observer := range a.observers {
		if err := observer.Notify(event); err != nil {
			slog.Error("Ошибка отправки события аудита", "err", err)
		}
	}
}

// реализует запись событий аудита в локальный файл.
type FileObserver struct {
	mu       sync.Mutex
	filePath string
}

// создает наблюдателя, записывающего события аудита в указанный файл.
func NewFileObserver(filePath string) *FileObserver {
	return &FileObserver{filePath: filePath}
}

// сериализует событие аудита в JSON и добавляет его новой строкой в конец файла.
func (f *FileObserver) Notify(event Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	file, err := os.OpenFile(f.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(data)
	return err
}

// реализует отправку событий аудита на удалённый HTTP-сервер.
type URLObserver struct {
	url    string
	client *http.Client
}

// создает наблюдателя, отправляющего события аудита методом POST по указанному URL.
func NewURLObserver(url string) *URLObserver {
	return &URLObserver{
		url: url,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// отправляет событие аудита по HTTP и проверяет, что сервер вернул статус 2xx.
func (u *URLObserver) Notify(event Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, u.url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := u.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Проверяем, что статус ответа успешный (200..299)
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("приёмник аудита вернул неуспешный статус: %d", resp.StatusCode)
	}

	return nil
}
