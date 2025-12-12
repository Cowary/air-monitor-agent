package models

// RegisterRequest структура для запроса регистрации агента
type RegisterRequest struct {
	Name      string `json:"name"`      // Имя агента
	IPAddress string `json:"ipAddress"` // IP адрес агента
	Port      int    `json:"port"`      // Порт агента
}

// RegisterResponse структура для ответа регистрации
type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
