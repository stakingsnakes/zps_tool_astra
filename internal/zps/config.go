package zps

import (
	"fmt"
	"strings"
)

type StepStatus string

const (
	StatusSuccess StepStatus = "success"
	StatusSkipped StepStatus = "skipped"
	StatusError   StepStatus = "error"
	StatusWarning StepStatus = "warning"
)

type StepResult struct {
	Name      string     `json:"name"`
	Reference string     `json:"reference"`
	Required  bool       `json:"required"`
	Status    StepStatus `json:"status"`
	Details   string     `json:"details,omitempty"`
	Command   string     `json:"command,omitempty"`
	ErrMsg    string     `json:"error,omitempty"`
}

// результат подписания одного файла
type FileSignResult struct {
	Path          string     `json:"path"`
	SignatureType string     `json:"signature_type,omitempty"`
	Status        StepStatus `json:"status"`
	ErrMsg        string     `json:"error,omitempty"`
}

// итоговая статистика
type Summary struct {
	Total   int `json:"total"`
	Success int `json:"success"`
	Skipped int `json:"skipped"`
	Errors  int `json:"errors"`
}

// полный отчёт о выполнении команды configure
type ConfigureReport struct {
	Timestamp string       `json:"timestamp"`
	Hostname  string       `json:"hostname"`
	Steps     []StepResult `json:"steps"`
	Summary   Summary      `json:"summary"`
}

// полный отчёт о выполнении команды sign
type SignReport struct {
	Timestamp string           `json:"timestamp"`
	Hostname  string           `json:"hostname"`
	KeyID     string           `json:"key_id"`
	KeySource string           `json:"key_source"`
	SignMode  string           `json:"sign_mode"`
	Files     []FileSignResult `json:"files"`
	Summary   Summary          `json:"summary"`
}

// параметры, переданные в команду sign из main.go
type SignOptions struct {
	GenKey     bool
	KeyPath    string
	FilePath   string
	FolderPath string
	Xattr      bool
}

const (
	digsigConfPath = "/etc/digsig/digsig_initramfs.conf"

	digsigConfBackupPath = digsigConfPath + ".bak"

	digsigKeysDir = "/etc/digsig/keys"

	digsigXattrKeysDir = "/etc/digsig/xattr_keys"
)

// Ссылки на официальные документы (ФСТЕК и Astra Linux)
const (
	// обоснование блокировки интерпретаторов (кроме bash)
	refInterpretersLock = "Руководство по безопасной настройке Astra Linux SE 1.8, п. 5.3 " +
		"«Ограничение использования интерпретаторов» / " +
		"Методический документ ФСТЕК России «Меры защиты информации в ГИС», " +
		"мера ОЦЛ.1 (Контроль целостности программного обеспечения)"

	// обоснование дополнительной блокировки интерпретатора bash
	refBashLock = "Руководство по безопасной настройке Astra Linux SE 1.8, п. 5.3 " +
		"«Ограничение использования bash» (дополнительная мера) / " +
		"Методический документ ФСТЕК России «Меры защиты информации в ГИС», " +
		"мера ОЦЛ.1 (Контроль целостности программного обеспечения)"

	// обоснование установки DIGSIG_ELF_MODE=1
	refDigsigConf = "Руководство администратора Astra Linux SE 1.8, раздел 13.2 " +
		"«Настройка ЗПС: параметры DIGSIG_ELF_MODE, DIGSIG_ELF_VERIFICATION_MODE и DIGSIG_XATTR_MODE " +
		"в /etc/digsig/digsig_initramfs.conf» / " +
		"Методический документ ФСТЕК России «Меры защиты информации в ГИС», " +
		"мера ОЦЛ.2 (Контроль целостности информации при передаче)"

	// обоснование пересборки initramfs после изменения конфигурации ЗПС
	refInitramfs = "Руководство администратора Astra Linux SE 1.8, раздел 13.3 " +
		"«Применение настроек ЗПС: обновление образа initramfs командой update-initramfs»"
)

func printBanner(title string) {
	line := strings.Repeat("===", 21)
	fmt.Println(line)
	fmt.Printf("  %s\n", title)
	fmt.Println(line)
}

func printStepHeader(num int, name, reference string) {
	fmt.Println()
	fmt.Printf("--- Шаг %d: %s\n", num, name)
	fmt.Printf("    [Рекомендация: %s]\n", reference)
	fmt.Println()
}

// горизонтальный разделитель
func printSeparator() {
	fmt.Println(strings.Repeat("-", 64))
}
