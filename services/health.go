package services

import (
	"air-monitor-agent/models"
	"fmt"
)

// HealthService интерфейс для сервиса health check
type HealthService interface {
	GetHealthStatus() (models.HealthResponse, error)
	GetAgentName() string
}

// healthService реализация HealthService
type healthService struct {
	agentName string
}

// NewHealthService создаёт новый экземпляр HealthService
func NewHealthService(agentName string) HealthService {
	return &healthService{
		agentName: agentName,
	}
}

// GetHealthStatus возвращает статус здоровья сервиса
func (s *healthService) GetHealthStatus() (models.HealthResponse, error) {
	// Валидация agentName
	if s.agentName == "" {
		return models.HealthResponse{}, fmt.Errorf("agent name cannot be empty")
	}

	return models.HealthResponse{
		Status:    "SUCCESS",
		AgentName: s.agentName,
	}, nil
}

// GetAgentName возвращает имя агента
func (s *healthService) GetAgentName() string {
	return s.agentName
}
