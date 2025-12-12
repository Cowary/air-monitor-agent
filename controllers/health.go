package controllers

import (
	"air-monitor-agent/models"
	"air-monitor-agent/services"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// HealthController контроллер для health endpoints
type HealthController struct {
	healthService services.HealthService
}

// NewHealthController создаёт новый экземпляр HealthController
func NewHealthController(healthService services.HealthService) *HealthController {
	return &HealthController{
		healthService: healthService,
	}
}

// HealthHandler HTTP обработчик для health check
func (c *HealthController) HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodGet {
		c.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Получаем статус от сервиса
	response, err := c.healthService.GetHealthStatus()
	if err != nil {
		log.Printf("Error getting health status: %v", err)
		c.sendErrorResponse(w, http.StatusInternalServerError, "Failed to get health status")
		return
	}

	// Отправляем успешный ответ
	c.sendSuccessResponse(w, response)
}

// RootHandler обработчик для корневого endpoint
func (c *HealthController) RootHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodGet {
		c.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	agentName := c.healthService.GetAgentName()
	message := fmt.Sprintf("Hello, this is the main endpoint. Agent: %s. Use /health for health checks.\n", agentName)

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, message)
}

// sendSuccessResponse отправляет успешный JSON ответ
func (c *HealthController) sendSuccessResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// sendErrorResponse отправляет JSON ответ с ошибкой
func (c *HealthController) sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := models.ErrorResponse{
		Error:   "ERROR",
		Message: message,
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		log.Printf("Error encoding error response: %v", err)
		http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
	}
}

// AddCORSHeaders добавляет CORS заголовки
func (c *HealthController) AddCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

// CORSHandler обработчик для CORS preflight запросов
func (c *HealthController) CORSHandler(w http.ResponseWriter, r *http.Request) {
	c.AddCORSHeaders(w)
	w.WriteHeader(http.StatusOK)
}

// Middleware для логирования запросов
func (c *HealthController) LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Логируем запрос
		log.Printf("Request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

		// Выполняем следующий обработчик
		next(w, r)

		// Логируем время выполнения
		duration := time.Since(start)
		log.Printf("Request completed in %v", duration)
	}
}
