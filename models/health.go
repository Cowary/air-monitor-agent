package models

// HealthResponse структура для ответа health endpoint
type HealthResponse struct {
	Status    string `json:"status"`    // Статус сервиса
	AgentName string `json:"agentName"` // Имя агента
}

// ErrorResponse структура для ошибок API
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
