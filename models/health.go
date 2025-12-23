package models

// HealthResponse структура для ответа health endpoint
type HealthResponse struct {
	Status    string `json:"status"`    // Статус сервиса
	AgentName string `json:"agentName"` // Имя агента
}
