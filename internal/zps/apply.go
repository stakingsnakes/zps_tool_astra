package zps

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/stakingsnakes/astra_zps_tool/internal/utils"
)

func RunConfigure() {
	printBanner("НАСТРОЙКА ЗАМКНУТОЙ ПРОГРАММНОЙ СРЕДЫ (ЗПС)")
	fmt.Println()
	fmt.Println("  Утилита выполнит настройку ЗПС в соответствии с рекомендациями")
	fmt.Println("  официальной документации Astra Linux SE и ФСТЕК России.")
	fmt.Println()

	var steps []StepResult
	confBackupCreated := false

	printStepHeader(1, "Блокировка интерпретаторов (кроме bash)", refInterpretersLock)
	step1 := lockInterpreters()
	steps = append(steps, step1)

	if step1.Required && step1.Status == StatusError {
		fmt.Printf("\n[ERROR] Критическая ошибка на обязательном шаге: %q\n", step1.Name)
		fmt.Println("[ERROR] Настройка ЗПС прервана. Устраните ошибку и повторите запуск.")
		generateConfigureReport(steps)
		os.Exit(1)
	}

	printSeparator()

	printStepHeader(2, "Блокировка интерпретатора bash (опционально)", refBashLock)
	step2 := askAndLockBash()
	steps = append(steps, step2)

	printSeparator()

	printStepHeader(3, "Включение проверки ELF-файлов и xattr ЭЦП", refDigsigConf)
	step3 := configureDigsigElfMode()
	steps = append(steps, step3)
	confBackupCreated = step3.Status == StatusSuccess

	if step3.Required && step3.Status == StatusError {
		restoreDigsigConfigBackupIfNeeded(confBackupCreated)
		fmt.Printf("\n[ERROR] Критическая ошибка на обязательном шаге: %q\n", step3.Name)
		fmt.Println("[ERROR] Настройка ЗПС прервана. Устраните ошибку и повторите запуск.")
		generateConfigureReport(steps)
		os.Exit(1)
	}

	printSeparator()

	printStepHeader(4, "Пересборка initramfs для применения настроек ЗПС", refInitramfs)
	step4 := rebuildInitramfs()
	steps = append(steps, step4)

	if step4.Required && step4.Status == StatusError {
		if restoreDigsigConfigBackupIfNeeded(confBackupCreated) {
			step4.Details += "; исходный конфигурационный файл восстановлен из резервной копии"
			steps[len(steps)-1] = step4
		}
		fmt.Printf("\n[ERROR] Критическая ошибка на обязательном шаге: %q\n", step4.Name)
		fmt.Println("[ERROR] Настройка ЗПС прервана. Устраните ошибку и повторите запуск.")
		generateConfigureReport(steps)
		os.Exit(1)
	}

	if confBackupCreated {
		fmt.Printf("  [INFO] Резервная копия конфигурации сохранена: %s\n", digsigConfBackupPath)
	}

	printSeparator()

	// сводка и генерация отчёта
	printConfigureSummary(steps)

	fmt.Println()
	fmt.Println(strings.Repeat("!", 64))
	fmt.Println("  ВАЖНО: Перезагрузите систему для применения всех изменений ЗПС.")
	fmt.Println(strings.Repeat("!", 64))
	fmt.Println()

	generateConfigureReport(steps)
}

func lockInterpreters() StepResult {
	s := StepResult{
		Name:      "Блокировка интерпретаторов (кроме bash)",
		Reference: refInterpretersLock,
		Required:  true,
		Command:   "astra-interpreters-lock enable",
	}

	result := utils.Run("astra-interpreters-lock", "enable")

	if result.Success() {
		fmt.Println("  [SUCCESS] Блокировка интерпретаторов (кроме bash) включена.")
		s.Status = StatusSuccess
		s.Details = "Ограничение запуска интерпретаторов активировано"
	} else {
		fmt.Println("  [ERROR] Не удалось заблокировать интерпретаторы.")
		s.Status = StatusError
		s.ErrMsg = result.Stderr
		s.Details = "Команда astra-interpreters-lock enable завершилась с ошибкой"
	}

	return s
}

func askAndLockBash() StepResult {
	s := StepResult{
		Name:      "Блокировка интерпретатора bash (опционально)",
		Reference: refBashLock,
		Required:  false,
	}

	fmt.Println("  [INFO] Блокировка bash повышает уровень безопасности ЗПС,")
	fmt.Println("         однако ограничивает выполнение shell-скриптов от root.")
	fmt.Println("         Решение остаётся за администратором безопасности.")
	fmt.Println()

	if !askYesNo("  Заблокировать интерпретатор bash? (astra-bash-lock enable)") {
		fmt.Println("  [INFO] Блокировка bash пропущена по решению администратора.")
		s.Status = StatusSkipped
		s.Details = "Пропущено по решению администратора безопасности"
		return s
	}

	s.Command = "astra-bash-lock enable"
	result := utils.Run("astra-bash-lock", "enable")

	if result.Success() {
		fmt.Println("  [SUCCESS] Интерпретатор bash заблокирован.")
		s.Status = StatusSuccess
		s.Details = "Блокировка bash активирована"
	} else {
		fmt.Println("  [ERROR] Не удалось заблокировать bash.")
		s.Status = StatusError
		s.ErrMsg = result.Stderr
		s.Details = "Команда astra-bash-lock enable завершилась с ошибкой"
	}

	return s
}

// включает проверку ELF-файлов, разрешает учитывать xattr-подписи
func configureDigsigElfMode() StepResult {
	s := StepResult{
		Name:      fmt.Sprintf("Установка DIGSIG_ELF_MODE=1, DIGSIG_ELF_VERIFICATION_MODE=3 и DIGSIG_XATTR_MODE=1 в %s", digsigConfPath),
		Reference: refDigsigConf,
		Required:  true,
		Command:   fmt.Sprintf("edit %s → DIGSIG_ELF_MODE=1, DIGSIG_ELF_VERIFICATION_MODE=3, DIGSIG_XATTR_MODE=1", digsigConfPath),
	}

	// чтение текущего содержимого файла конфигурации
	data, err := os.ReadFile(digsigConfPath)
	if err != nil {
		fmt.Printf("  [ERROR] Не удалось прочитать файл %s: %v\n", digsigConfPath, err)
		s.Status = StatusError
		s.ErrMsg = err.Error()
		return s
	}

	if err := os.WriteFile(digsigConfBackupPath, data, 0600); err != nil {
		fmt.Printf("  [ERROR] Не удалось создать резервную копию %s: %v\n", digsigConfBackupPath, err)
		s.Status = StatusError
		s.ErrMsg = err.Error()
		s.Details = "Настройка прервана до изменения конфигурационного файла"
		return s
	}
	fmt.Printf("  [INFO] Создана резервная копия: %s\n", digsigConfBackupPath)

	lines := strings.Split(string(data), "\n")
	lines = setDigsigConfigParam(lines, "DIGSIG_ELF_MODE", "1")
	lines = setDigsigConfigParam(lines, "DIGSIG_ELF_VERIFICATION_MODE", "3")
	lines = setDigsigConfigParam(lines, "DIGSIG_XATTR_MODE", "1")

	newContent := strings.Join(lines, "\n")
	if err := os.WriteFile(digsigConfPath, []byte(newContent), 0644); err != nil {
		fmt.Printf("  [ERROR] Не удалось записать файл %s: %v\n", digsigConfPath, err)
		restoreDigsigConfigBackupIfNeeded(true)
		s.Status = StatusError
		s.ErrMsg = err.Error()
		s.Details = "Исходный конфигурационный файл восстановлен из резервной копии"
		return s
	}

	fmt.Printf("  [SUCCESS] DIGSIG_ELF_MODE=1 установлен в %s.\n", digsigConfPath)
	fmt.Printf("  [SUCCESS] DIGSIG_ELF_VERIFICATION_MODE=3 разрешает ELF-проверку по встроенной, xattr или отсоединённой подписи.\n")
	fmt.Printf("  [SUCCESS] DIGSIG_XATTR_MODE=1 включает штатную проверку прикреплённой ЭЦП в расширенных атрибутах.\n")
	s.Status = StatusSuccess
	s.Details = "Параметры DIGSIG_ELF_MODE=1, DIGSIG_ELF_VERIFICATION_MODE=3 и DIGSIG_XATTR_MODE=1 установлены; резервная копия сохранена; изменение вступит в силу после пересборки initramfs"
	return s
}

func restoreDigsigConfigBackupIfNeeded(backupCreated bool) bool {
	if !backupCreated {
		return false
	}

	data, err := os.ReadFile(digsigConfBackupPath)
	if err != nil {
		fmt.Printf("  [ERROR] Не удалось прочитать резервную копию %s: %v\n", digsigConfBackupPath, err)
		return false
	}

	if err := os.WriteFile(digsigConfPath, data, 0644); err != nil {
		fmt.Printf("  [ERROR] Не удалось восстановить %s из резервной копии: %v\n", digsigConfPath, err)
		return false
	}

	fmt.Printf("  [SUCCESS] Исходный файл %s восстановлен из %s.\n", digsigConfPath, digsigConfBackupPath)
	return true
}

// заменяет существующий параметр, включая закомментированный,
// или добавляет его в конец конфигурационного файла.
func setDigsigConfigParam(lines []string, name, value string) []string {
	target := fmt.Sprintf("%s=%s", name, value)

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		uncommented := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
		if strings.HasPrefix(uncommented, name+"=") {
			lines[i] = target
			fmt.Printf("  [INFO] Параметр %s найден в строке %d — устанавливаем значение %s.\n", name, i+1, value)
			return lines
		}
	}

	fmt.Printf("  [INFO] Параметр %s отсутствовал — добавлен в конец файла.\n", name)
	return append(lines, target)
}

func rebuildInitramfs() StepResult {
	s := StepResult{
		Name:      "Пересборка initramfs (update-initramfs -u -k all)",
		Reference: refInitramfs,
		Required:  true,
		Command:   "update-initramfs -u -k all",
	}

	fmt.Println("  [INFO] Пересборка initramfs для всех установленных ядер.")
	fmt.Println("  [INFO] Это может занять некоторое время...")

	result := utils.Run("update-initramfs", "-u", "-k", "all")

	if result.Success() {
		fmt.Println("  [SUCCESS] initramfs успешно пересобран.")
		s.Status = StatusSuccess
		s.Details = "настройки ЗПС будут применены после перезагрузки"
	} else {
		fmt.Println("  [ERROR] Ошибка при пересборке initramfs.")
		s.Status = StatusError
		s.ErrMsg = result.Stderr
		s.Details = "Команда update-initramfs -u -k all завершилась с ошибкой"
	}

	return s
}

// выводит итоговую таблицу по всем шагам настройки ЗПС
func printConfigureSummary(steps []StepResult) {
	var success, skipped, errors int
	for _, s := range steps {
		switch s.Status {
		case StatusSuccess:
			success++
		case StatusSkipped:
			skipped++
		case StatusError:
			errors++
		}
	}

	printBanner("ИТОГИ НАСТРОЙКИ ЗПС")
	fmt.Printf("  Всего шагов : %d\n", len(steps))
	fmt.Printf("  Выполнено   : %d\n", success)
	fmt.Printf("  Пропущено   : %d\n", skipped)
	fmt.Printf("  Ошибок      : %d\n", errors)

	fmt.Println()
	if errors == 0 {
		fmt.Println("  [SUCCESS] Настройка ЗПС завершена успешно.")
	} else {
		fmt.Printf("  [WARNING] Настройка завершена с ошибками (%d). Подробности — в отчёте.\n", errors)
	}
}

// выводит вопрос и ожидает ответа пользователя (y/n)
func askYesNo(question string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [y/N]: ", question)

	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes" || response == "да"
}

// возвращает текущую дату и время в читаемом формате
func currentTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// возвращает метку времени для использования в именах файлов
func fileTimestamp() string {
	return time.Now().Format("20060102_150405")
}
