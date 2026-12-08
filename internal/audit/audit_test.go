package audit

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAuditor_NotifyAll(t *testing.T) {
	tmpDir := t.TempDir()
	auditFile := filepath.Join(tmpDir, "audit.log")

	receivedCh := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case receivedCh <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	auditor := NewAuditor()
	auditor.Register(NewFileObserver(auditFile))
	auditor.Register(NewURLObserver(srv.URL))

	auditor.NotifyAll([]string{"Alloc", "PollCount"}, "192.168.0.42:12345")

	data, err := os.ReadFile(auditFile)
	if err != nil {
		t.Fatalf("не удалось прочитать файл аудита: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "192.168.0.42") || !strings.Contains(content, "Alloc") {
		t.Errorf("неожиданное содержимое файла аудита: %s", content)
	}

	select {
	case <-receivedCh:
	case <-time.After(time.Second):
		t.Errorf("ожидался HTTP-запрос на сервер аудита, но он не пришел")
	}
}

func TestURLObserver_Non2xxStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	obs := NewURLObserver(srv.URL)
	err := obs.Notify(Event{Timestamp: 123, Metrics: []string{"Alloc"}, IPAddress: "127.0.0.1"})
	if err == nil {
		t.Errorf("ожидалась ошибка при статусе 500 от приёмника аудита, но получено nil")
	}
}

func TestEvent_Reset(t *testing.T) {
	ev := &Event{
		Timestamp: 12345,
		Metrics:   []string{"Alloc"},
		IPAddress: "127.0.0.1",
	}
	ev.Reset()
	if ev.Timestamp != 0 || len(ev.Metrics) != 0 || ev.IPAddress != "" {
		t.Errorf("ожидался полный сброс полей Event после Reset()")
	}
}
