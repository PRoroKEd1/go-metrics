package agent

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	models "github.com/PRoroKEd1/go-metrics/internal/model"
)

func TestNewMemStorage(t *testing.T) {
	storage := NewMemStorage()

	snapshot := storage.GetMetricsSnapshotAndReset()
	if snapshot == nil {
		t.Errorf("Ошибка: GetMetricsSnapshot вернул nil, хранилище не инициализировано корректно")
	}
}

func TestAgentMetrics(t *testing.T) {
	storage := NewMemStorage()
	storage.SetGauge("RandomValue", 0.123)
	storage.IncrementCounter("PollCount", 1)
	storage.IncrementCounter("PollCount", 1)

	snapshot := storage.GetMetricsSnapshotAndReset()

	var foundGauge bool
	var foundCounter bool

	for _, m := range snapshot {
		if m.ID == "RandomValue" && m.MType == "gauge" {
			foundGauge = true
			if m.Value == nil || *m.Value != 0.123 {
				t.Errorf("Ожидалось значение RandomValue 0.123, получено %v", *m.Value)
			}
		}
		if m.ID == "PollCount" && m.MType == "counter" {
			foundCounter = true
			if m.Delta == nil || *m.Delta != 2 {
				t.Errorf("Ожидалось значение PollCount 2, получено %v", *m.Delta)
			}
		}
	}

	if !foundGauge {
		t.Errorf("Метрика RandomValue не найдена в снапшоте")
	}
	if !foundCounter {
		t.Errorf("Метрика PollCount не найдена в снапшоте")
	}
}

func TestCompress(t *testing.T) {

	data := []byte("hello metrics")

	result, err := compress(data)

	if err != nil {
		t.Fatal(err)
	}

	reader, err := gzip.NewReader(
		bytes.NewReader(result),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer reader.Close()

	buf := new(bytes.Buffer)

	_, err = buf.ReadFrom(reader)

	if err != nil {
		t.Fatal(err)
	}

	if buf.String() != string(data) {
		t.Fatalf(
			"ожидалось %s получили %s",
			data,
			buf.String(),
		)
	}
}

func TestSendMetrics(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				if r.URL.Path != "/updates/" {
					t.Fatal("неверный путь")
				}

				w.WriteHeader(http.StatusOK)
			},
		),
	)

	defer server.Close()

	addr := strings.TrimPrefix(
		server.URL,
		"http://",
	)

	value := 10.0

	metrics := []models.Metrics{
		{
			ID:    "Test",
			MType: "gauge",
			Value: &value,
		},
	}

	sendMetrics(
		addr,
		metrics,
		"",
	)
}

func BenchmarkCompress(b *testing.B) {
	data := []byte(strings.Repeat("metric_payload_data_for_benchmark_", 50))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = compress(data)
	}
}

func BenchmarkGetMetricsSnapshotAndReset(b *testing.B) {
	storage := NewMemStorage()
	for i := 0; i < 30; i++ {
		storage.SetGauge(fmt.Sprintf("GaugeMetric_%d", i), float64(i)*1.23)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		storage.IncrementCounter("PollCount", 10)
		b.StartTimer()

		_ = storage.GetMetricsSnapshotAndReset()
	}
}

func TestCollectorsAndWorker(t *testing.T) {
	store := NewMemStorage()

	go collectRuntimeMetrics(store, 5*time.Millisecond)
	go collectExtraMetrics(store, 5*time.Millisecond)

	var snapshot []models.Metrics
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		snapshot = store.GetMetricsSnapshotAndReset()
		if len(snapshot) > 1 {
			break
		}
		ticker := time.NewTimer(5 * time.Millisecond)
		<-ticker.C
	}

	if len(snapshot) == 0 {
		t.Fatalf("ожидались собранные метрики, но снапшот пуст")
	}

	snapshot[0].Reset()
	if snapshot[0].ID != "" {
		t.Errorf("ожидался пустой ID после Reset()")
	}

	received := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case received <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	jobs := make(chan []models.Metrics, 1)
	jobs <- snapshot
	close(jobs)

	worker(1, jobs, addr, "secret-key")

	select {
	case <-received:
	case <-time.After(time.Second):
		t.Errorf("воркер не отправил метрики на сервер")
	}
}
