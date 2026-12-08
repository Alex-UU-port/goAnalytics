package model

// Event — одна метрика от IoT-устройства или API-клиента.
// JSON-теги задают формат приёма по HTTP.
type Event struct {
	Timestamp int64   `json:"timestamp"`  // Unix-время в секундах
	CPU       float64 `json:"cpu"`        // загрузка CPU, 0..100
	RPS       float64 `json:"rps"`        // запросов в секунду
	IsAnomaly bool    `json:"is_anomaly"` // эталонная метка (только для синтетики)
}
