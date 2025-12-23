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

//func main() {
//	// Пример 1: Выполнение команды обновления CachyOS (paru -Syu --noconfirm)
//	// ВНИМАНИЕ: Запуск команд обновления системы может потребовать root прав
//	// и обычно не рекомендуется делать это автоматически из другого приложения без явного согласия пользователя.
//	// Комментируем этот пример для безопасности.
//	/*
//	   fmt.Println("--- Пример обновления CachyOS (закомментировано для безопасности) ---")
//	   updateCmd := "paru"
//	   updateArgs := []string{"-Syu", "--noconfirm"}
//	   updateOutput, err := executeCommand(updateCmd, updateArgs...)
//	   if err != nil {
//	       log.Printf("Ошибка при выполнении обновления: %v", err)
//	   } else {
//	       fmt.Printf("Вывод обновления:\n%s\n", updateOutput)
//	   }
//	*/
//
//	// Пример 2: Получение статистики Docker (docker stats --no-stream)
//	fmt.Println("--- Пример получения статистики Docker ---")
//	dockerCmd := "echo \"6127\" | sudo -S docker ps -a"
//	//dockerArgs := []string{"stats", "--no-stream", "--format", "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}"} // Форматируем вывод для читаемости
//	//dockerOutput, err := services.ExecuteCommand(dockerCmd, dockerArgs...)
//	dockerOutput, err := services.ExecuteShellCommand(dockerCmd)
//	if err != nil {
//		log.Printf("Ошибка при выполнении 'docker stats': %v", err)
//		// Вывод может быть частичным, если команда завершилась с ошибкой
//		// fmt.Printf("Частичный вывод docker stats (если был):\n%s\n", dockerOutput)
//	} else {
//		// Записываем результат в переменную
//		statsResult := dockerOutput
//		// Выводим результат
//		fmt.Printf("Результат команды 'docker stats':\n%s\n", statsResult)
//	}
//
//	// Пример 3: Другая команда, например, получить текущую дату
//	fmt.Println("--- Пример получения текущей даты ---")
//	dateCmd := "date"
//	dateOutput, err := services.ExecuteCommand(dateCmd) // Нет аргументов
//	if err != nil {
//		log.Printf("Ошибка при выполнении 'date': %v", err)
//	} else {
//		currentDate := dateOutput
//		fmt.Printf("Текущая дата:\n%s\n", currentDate)
//	}
//
//}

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

	// Получаем логин для выполнения команд (по умолчанию admin)
	executorLogin := os.Getenv("EXECUTOR_LOGIN")
	if executorLogin == "" {
		executorLogin = "admin"
	}

	// Получаем пароль для выполнения команд (по умолчанию password)
	executorPassword := os.Getenv("EXECUTOR_PASSWORD")
	if executorPassword == "" {
		executorPassword = "password"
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

	// Создаём контроллеры
	healthController := controllers.NewHealthController(healthService)
	executorController := controllers.NewExecutorController(executorLogin, executorPassword)

	// Регистрируем обработчики с middleware для логирования
	http.HandleFunc("/health", healthController.LoggingMiddleware(healthController.HealthHandler))
	http.HandleFunc("/", healthController.LoggingMiddleware(healthController.RootHandler))
	http.HandleFunc("/execute", executorController.LoggingMiddleware(executorController.ExecuteCommandHandler))
	http.HandleFunc("/execute-shell", executorController.LoggingMiddleware(executorController.ExecuteShellCommandHandler))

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
