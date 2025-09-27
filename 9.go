package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Metrics struct {
	mutex        sync.RWMutex
	successCount int
	errorCount   int
	totalTime    time.Duration
	requestCount int
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) AddSuccess(responseTime time.Duration) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.successCount++
	m.requestCount++
	m.totalTime += responseTime
}

func (m *Metrics) AddError() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.errorCount++
	m.requestCount++
}

func (m *Metrics) Report() {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	avgTime := time.Duration(0)
	if m.requestCount > 0 {
		avgTime = m.totalTime / time.Duration(m.requestCount)
	}

	fmt.Println("\n отчет ")
	fmt.Printf("Успешные запросы: %d\n", m.successCount)
	fmt.Printf("Ошибочные запросы: %d\n", m.errorCount)
	fmt.Printf("Всего запросов: %d\n", m.requestCount)
	fmt.Printf("Среднее время ответа: %v\n", avgTime)

	successRate := 0.0
	if m.requestCount > 0 {
		successRate = float64(m.successCount) / float64(m.requestCount) * 100
	}
	fmt.Printf("Успешность: %.1f%%\n", successRate)
}

func makeRequest(metrics *Metrics, workerID int, wg *sync.WaitGroup) {
	defer wg.Done()

	processingTime := time.Millisecond * time.Duration(rand.Intn(200)+50)
	time.Sleep(processingTime)
	isSuccess := rand.Intn(100) < 90

	if isSuccess {
		metrics.AddSuccess(processingTime)
		fmt.Printf("Воркер %d: Успешный запрос (%v)\n", workerID, processingTime)
	} else {
		metrics.AddError()
		fmt.Printf("Воркер %d: Ошибка запроса\n", workerID)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	metrics := NewMetrics()
	var wg sync.WaitGroup

	numWorkers := 5
	requestsPerWorker := 4

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < requestsPerWorker; j++ {
				makeRequest(metrics, workerID, &wg)
				time.Sleep(time.Millisecond * 100)
			}
		}(i)
	}

	go func() {
		for i := 0; i < 3; i++ {
			time.Sleep(800 * time.Millisecond)
			metrics.Report()
		}
	}()
	wg.Wait()

	fmt.Println("\n финальный отчет:")
	metrics.Report()
}
