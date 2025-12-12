package services

import (
	"air-monitor-agent/models"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

// RegistrationService интерфейс для сервиса регистрации агента
type RegistrationService interface {
	RegisterAgent() error
}

// registrationService реализация RegistrationService
type registrationService struct {
	hostAddress string
	agentName   string
	port        int
}

// NewRegistrationService создаёт новый экземпляр RegistrationService
func NewRegistrationService(hostAddress, agentName string, port int) RegistrationService {
	return &registrationService{
		hostAddress: hostAddress,
		agentName:   agentName,
		port:        port,
	}
}

// getLocalIP получает локальный IP адрес
func (s *registrationService) getLocalIP() (string, error) {
	// Пытаемся получить локальный IP адрес через UDP соединение
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", fmt.Errorf("failed to get local IP: %v", err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// RegisterAgent выполняет регистрацию агента на центральном сервере
func (s *registrationService) RegisterAgent() error {
	// Получаем локальный IP адрес
	localIP, err := s.getLocalIP()
	if err != nil {
		log.Printf("Warning: Could not get local IP: %v", err)
		localIP = "unknown"
	}

	// Подготавливаем данные для регистрации
	registerData := models.RegisterRequest{
		Name:      s.agentName,
		IPAddress: localIP,
		Port:      s.port,
	}

	// Кодируем данные в JSON
	jsonData, err := json.Marshal(registerData)
	if err != nil {
		return fmt.Errorf("failed to marshal registration data: %v", err)
	}

	// Формируем URL для регистрации
	registerURL := fmt.Sprintf("%s/api/agent/register", s.hostAddress)
	log.Printf("Registering agent at %s with IP %s", registerURL, localIP)

	// Создаём HTTP клиент с таймаутом
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Выполняем POST запрос
	resp, err := client.Post(registerURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to register agent at %s: %v", registerURL, err)
	}
	defer resp.Body.Close()

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("registration failed with status code: %d", resp.StatusCode)
	}

	// Декодируем ответ
	var registerResp models.RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&registerResp); err != nil {
		log.Printf("Warning: Could not decode registration response: %v", err)
	} else {
		log.Printf("Registration response: %s", registerResp.Message)
	}

	log.Printf("Agent %s successfully registered at %s with IP %s", s.agentName, registerURL, localIP)
	return nil
}
