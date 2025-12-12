package main

import (
	"air-monitor-agent/controllers"
	"air-monitor-agent/services"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	// Получаем имя агента из переменной окружения
	agentName := os.Getenv("AGENT_NAME")
	if agentName == "" {
		log.Fatal("FATAL: Environment variable AGENT_NAME is required but not set. Application cannot start.")
	}

	// Получаем host адрес для регистрации из переменной окружения
	hostAddress := os.Getenv("HOST_ADDRESS")
	if hostAddress == "" {
		log.Fatal("FATAL: Environment variable HOST_ADDRESS is required but not set. Application cannot start.")
	}

	// Получаем порт из переменной окружения (по умолчанию 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	portNum, errNum := strconv.Atoi(port)
	if errNum != nil {
		fmt.Printf("Ошибка преобразования: %v\n", errNum)
		return
	}
	fmt.Printf("Port: %d\n", portNum)
	// Создаём сервис регистрации и выполняем регистрацию агента
	registrationService := services.NewRegistrationService(hostAddress, agentName, portNum)

	fmt.Printf("Registering agent %s at %s...\n", agentName, hostAddress+":"+port)
	if err := registrationService.RegisterAgent(); err != nil {
		log.Printf("Warning: Agent registration failed: %v", err)
		// Не прерываем выполнение, так как агент может работать и без регистрации
	} else {
		fmt.Println("Agent registration successful!")
	}

	// Небольшая пауза для обеспечения стабильности
	time.Sleep(1 * time.Second)

	// Создаём сервис для health check
	healthService := services.NewHealthService(agentName)

	// Создаём контроллер
	healthController := controllers.NewHealthController(healthService)

	// Регистрируем обработчики с middleware для логирования
	http.HandleFunc("/health", healthController.LoggingMiddleware(healthController.HealthHandler))
	http.HandleFunc("/", healthController.LoggingMiddleware(healthController.RootHandler))

	// Добавляем CORS обработчик для preflight запросов
	http.HandleFunc("/cors", healthController.CORSHandler)

	// Конфигурация сервера
	fmt.Printf("Server starting on port %s...\n", port)
	fmt.Printf("Health endpoint available at: http://localhost:%s/health\n", port)
	fmt.Printf("Root endpoint available at: http://localhost:%s/\n", port)
	fmt.Printf("Agent Name: %s\n", agentName)

	// Запускаем HTTP сервер
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
		log.Fatal("Server startup failed")
	}
}
