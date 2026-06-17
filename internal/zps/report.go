package zps

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func generateConfigureReport(steps []StepResult) {
	hostname, _ := os.Hostname()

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

	report := ConfigureReport{
		Timestamp: currentTimestamp(),
		Hostname:  hostname,
		Steps:     steps,
		Summary: Summary{
			Total:   len(steps),
			Success: success,
			Skipped: skipped,
			Errors:  errors,
		},
	}

	ts := fileTimestamp()
	jsonPath := fmt.Sprintf("report_configure_%s.json", ts)
	mdPath := fmt.Sprintf("report_configure_%s.md", ts)

	writeJSON(jsonPath, report)
	writeMarkdown(mdPath, buildConfigureMarkdown(report))
}

func generateSignReport(keyID, keySource, signMode string, files []FileSignResult) {
	hostname, _ := os.Hostname()

	var signed, skipped, errors int
	for _, f := range files {
		switch f.Status {
		case StatusSuccess:
			signed++
		case StatusSkipped:
			skipped++
		case StatusError:
			errors++
		}
	}

	report := SignReport{
		Timestamp: currentTimestamp(),
		Hostname:  hostname,
		KeyID:     keyID,
		KeySource: keySource,
		SignMode:  signMode,
		Files:     files,
		Summary: Summary{
			Total:   len(files),
			Success: signed,
			Skipped: skipped,
			Errors:  errors,
		},
	}

	ts := fileTimestamp()
	jsonPath := fmt.Sprintf("report_sign_%s.json", ts)
	mdPath := fmt.Sprintf("report_sign_%s.md", ts)

	writeJSON(jsonPath, report)
	writeMarkdown(mdPath, buildSignMarkdown(report))
}

func writeJSON(path string, v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("[ERROR] Не удалось сериализовать отчёт в JSON: %v\n", err)
		return
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		fmt.Printf("[ERROR] Не удалось сохранить JSON-отчёт (%s): %v\n", path, err)
		return
	}
	absPath, _ := filepath.Abs(path)
	fmt.Printf("[INFO] JSON-отчёт сохранён: %s\n", absPath)
}

func writeMarkdown(path string, content string) {
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		fmt.Printf("[ERROR] Не удалось сохранить Markdown-отчёт (%s): %v\n", path, err)
		return
	}
	absPath, _ := filepath.Abs(path)
	fmt.Printf("[INFO] Markdown-отчёт сохранён: %s\n", absPath)
}

func buildConfigureMarkdown(report ConfigureReport) string {
	var b strings.Builder

	b.WriteString("# Отчёт о настройке Замкнутой программной среды (ЗПС)\n\n")
	b.WriteString("## Общая информация\n\n")
	writeMDField(&b, "Дата и время", report.Timestamp)
	writeMDField(&b, "Хост", report.Hostname)
	writeMDField(&b, "Команда", "configure")
	writeMDField(&b, "Итог", resultText(report.Summary.Errors))
	b.WriteString("\n")

	b.WriteString("## Сводка\n\n")
	writeSummaryTable(&b, report.Summary, "Всего шагов", "Выполнено")

	b.WriteString("## Шаги настройки\n\n")
	b.WriteString("| # | Шаг | Команда | Статус | Подробности |\n")
	b.WriteString("|---|-----|---------|--------|-------------|\n")
	for i, step := range report.Steps {
		details := step.Details
		if step.ErrMsg != "" {
			details = step.ErrMsg
		}
		if step.Reference != "" {
			details = strings.TrimSpace(details + "\n\nРекомендация: " + step.Reference)
		}
		b.WriteString(fmt.Sprintf(
			"| %d | %s | %s | %s | %s |\n",
			i+1,
			mdCell(step.Name),
			mdCell(emptyDash(step.Command)),
			mdCell(statusText(step.Status)),
			mdCell(emptyDash(details)),
		))
	}

	b.WriteString("\n")
	b.WriteString("_Отчёт сгенерирован утилитой zps_tool._\n")
	return b.String()
}

func buildSignMarkdown(report SignReport) string {
	var b strings.Builder

	b.WriteString("# Отчёт о подписании ELF-файлов\n\n")
	b.WriteString("## Общая информация\n\n")
	writeMDField(&b, "Дата и время", report.Timestamp)
	writeMDField(&b, "Хост", report.Hostname)
	writeMDField(&b, "Команда", "sign")
	writeMDField(&b, "Источник ключа", keySourceText(report.KeySource))
	writeMDField(&b, "Fingerprint ключа", report.KeyID)
	writeMDField(&b, "Тип подписи", signModeText(report.SignMode))
	writeMDField(&b, "Итог", resultText(report.Summary.Errors))
	b.WriteString("\n")

	b.WriteString("## Сводка\n\n")
	writeSummaryTable(&b, report.Summary, "Обработано файлов", "Подписано")

	b.WriteString("## Результаты подписания\n\n")
	b.WriteString("| # | Файл | Тип подписи | Статус | Подробности |\n")
	b.WriteString("|---|------|-------------|--------|-------------|\n")
	for i, file := range report.Files {
		b.WriteString(fmt.Sprintf(
			"| %d | %s | %s | %s | %s |\n",
			i+1,
			mdCell(file.Path),
			mdCell(signModeText(file.SignatureType)),
			mdCell(statusText(file.Status)),
			mdCell(emptyDash(file.ErrMsg)),
		))
	}

	b.WriteString("\n")
	b.WriteString("## Напоминание\n\n")
	b.WriteString("После добавления публичного ключа и подписания файлов необходимо выполнить:\n\n")
	b.WriteString("```bash\n")
	b.WriteString("sudo update-initramfs -u -k all\n")
	b.WriteString("sudo reboot\n")
	b.WriteString("```\n\n")
	b.WriteString("_Отчёт сгенерирован утилитой zps_tool._\n")
	return b.String()
}

func writeMDField(b *strings.Builder, name, value string) {
	b.WriteString(fmt.Sprintf("- **%s:** %s\n", name, emptyDash(value)))
}

func writeSummaryTable(b *strings.Builder, summary Summary, totalLabel, successLabel string) {
	b.WriteString("| Показатель | Значение |\n")
	b.WriteString("|------------|----------|\n")
	b.WriteString(fmt.Sprintf("| %s | %d |\n", mdCell(totalLabel), summary.Total))
	b.WriteString(fmt.Sprintf("| %s | %d |\n", mdCell(successLabel), summary.Success))
	b.WriteString(fmt.Sprintf("| Пропущено | %d |\n", summary.Skipped))
	b.WriteString(fmt.Sprintf("| Ошибок | %d |\n\n", summary.Errors))
}

func resultText(errors int) string {
	if errors == 0 {
		return "Успешно"
	}
	return "Завершено с ошибками"
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func mdCell(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.ReplaceAll(value, "\n", "<br>")
	value = strings.ReplaceAll(value, "|", "\\|")
	return value
}

func statusText(s StepStatus) string {
	switch s {
	case StatusSuccess:
		return "Выполнено"
	case StatusError:
		return "Ошибка"
	case StatusSkipped:
		return "Пропущено"
	case StatusWarning:
		return "Предупреждение"
	default:
		return strings.ToUpper(string(s))
	}
}

func keySourceText(source string) string {
	switch source {
	case "generated":
		return "Сгенерирован"
	case "imported":
		return "Импортирован из файла"
	default:
		return source
	}
}

func signModeText(mode string) string {
	switch mode {
	case "embedded_elf":
		return "Встроенная ELF (-E)"
	case "xattr":
		return "Xattr (-X)"
	default:
		return mode
	}
}
