package services

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// ExecuteCommand выполняет команду и возвращает её вывод в виде строки.
func ExecuteCommand(name string, args ...string) (string, error) {
	// Создаём команду с указанным именем и аргументами
	cmd := exec.Command(name, args...)

	// Запускаем команду и захватываем её стандартный вывод и ошибку
	output, err := cmd.Output()

	// Если команда завершилась с ошибкой (например, код возврата != 0),
	// err будет содержать информацию об этом.
	if err != nil {
		// Важно: err содержит информацию о сбое выполнения команды,
		// но возможно, что команда завершилась с кодом != 0, но Output всё равно вернул часть вывода.
		// В таких случаях output может быть непустым, а err будет типа *exec.ExitError.
		// Для простоты в этом примере мы возвращаем ошибку, если что-то пошло не так.
		// Если нужно обрабатывать вывод даже при exit коде != 0, используйте cmd.CombinedOutput() и анализируйте вручную.
		return "", fmt.Errorf("failed to execute command '%s': %v", strings.Join(append([]string{name}, args...), " "), err)
	}

	// Преобразуем []byte в строку, убирая символы новой строки в конце (опционально)
	result := string(output)
	// result = strings.TrimSpace(result) // Можно раскомментировать, если нужно убрать лишние пробельные символы по краям

	return result, nil
}

// ExecuteShellCommand выполняет команду через shell (например, bash или sh).
// Это позволяет использовать pipe (|), перенаправления и т.д.
func ExecuteShellCommand(command string) (string, error) {
	// Запускаем команду через `sh -c "command_string"`
	cmd := exec.Command("sh", "-c", command)
	output, err := cmd.Output()
	if err != nil {
		// Выводим ошибку, включая stderr, если возможно
		if exitError, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("command '%s' failed with stderr: %s", command, string(exitError.Stderr))
		}
		return "", fmt.Errorf("failed to execute shell command '%s': %v", command, err)
	}
	result := string(output)
	return result, nil
}

func main() {
	// Пример 1: Выполнение команды обновления CachyOS (paru -Syu --noconfirm)
	// ВНИМАНИЕ: Запуск команд обновления системы может потребовать root прав
	// и обычно не рекомендуется делать это автоматически из другого приложения без явного согласия пользователя.
	// Комментируем этот пример для безопасности.
	/*
	   fmt.Println("--- Пример обновления CachyOS (закомментировано для безопасности) ---")
	   updateCmd := "paru"
	   updateArgs := []string{"-Syu", "--noconfirm"}
	   updateOutput, err := ExecuteCommand(updateCmd, updateArgs...)
	   if err != nil {
	       log.Printf("Ошибка при выполнении обновления: %v", err)
	   } else {
	       fmt.Printf("Вывод обновления:\n%s\n", updateOutput)
	   }
	*/

	// Пример 2: Получение статистики Docker (docker stats --no-stream)
	fmt.Println("--- Пример получения статистики Docker ---")
	dockerCmd := "docker"
	dockerArgs := []string{"stats", "--no-stream", "--format", "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}"} // Форматируем вывод для читаемости
	dockerOutput, err := ExecuteCommand(dockerCmd, dockerArgs...)
	if err != nil {
		log.Printf("Ошибка при выполнении 'docker stats': %v", err)
		// Вывод может быть частичным, если команда завершилась с ошибкой
		// fmt.Printf("Частичный вывод docker stats (если был):\n%s\n", dockerOutput)
	} else {
		// Записываем результат в переменную
		statsResult := dockerOutput
		// Выводим результат
		fmt.Printf("Результат команды 'docker stats':\n%s\n", statsResult)
	}

	// Пример 3: Другая команда, например, получить текущую дату
	fmt.Println("--- Пример получения текущей даты ---")
	dateCmd := "date"
	dateOutput, err := ExecuteCommand(dateCmd) // Нет аргументов
	if err != nil {
		log.Printf("Ошибка при выполнении 'date': %v", err)
	} else {
		currentDate := dateOutput
		fmt.Printf("Текущая дата:\n%s\n", currentDate)
	}
}
