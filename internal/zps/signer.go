package zps

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/stakingsnakes/astra_zps_tool/internal/utils"
)

func RunSign(opts SignOptions) {
	signMode := "embedded_elf"
	signModeLabel := "встроенная ELF-подпись (-E)"
	keyDir := digsigKeysDir
	if opts.Xattr {
		signMode = "xattr"
		signModeLabel = "подпись в расширенных атрибутах ФС (-X)"
		keyDir = digsigXattrKeysDir
	}

	printBanner("ПОДПИСЬ ELF-ФАЙЛОВ (GOST R34.10-2012)")
	fmt.Println()
	fmt.Printf("  [INFO] Режим подписи: %s\n", signModeLabel)
	fmt.Printf("  [INFO] Каталог публичного ключа для проверки: %s\n", keyDir)
	fmt.Println()

	var fingerprint string
	var passphrase string
	var keySource string

	if opts.GenKey {
		fmt.Println("--- Генерация нового ключа GOST R34.10-2012 256 бит ---")
		fmt.Println()

		fp, pass, err := generateGOSTKey(keyDir)
		if err != nil {
			fmt.Printf("[ERROR] Ошибка генерации ключа: %v\n", err)
			os.Exit(1)
		}
		fingerprint = fp
		passphrase = pass
		keySource = "generated"
		fmt.Printf("  [SUCCESS] Ключ сгенерирован. Отпечаток (fingerprint): %s\n", fingerprint)

	} else {
		absKey, err := filepath.Abs(opts.KeyPath)
		if err != nil {
			fmt.Printf("[ERROR] Неверный путь к ключу: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("--- Импорт существующего ключа: %s ---\n", absKey)
		fmt.Println()

		fp, pass, err := importKey(absKey, keyDir)
		if err != nil {
			fmt.Printf("[ERROR] Ошибка импорта ключа: %v\n", err)
			os.Exit(1)
		}
		fingerprint = fp
		passphrase = pass
		keySource = "imported"
		fmt.Printf("  [SUCCESS] Ключ импортирован. Отпечаток (fingerprint): %s\n", fingerprint)
	}

	fmt.Println()
	printSeparator()

	var results []FileSignResult

	if opts.FilePath != "" {
		absPath, err := filepath.Abs(opts.FilePath)
		if err != nil {
			fmt.Printf("[ERROR] Не удалось определить абсолютный путь к файлу: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("--- Подпись файла: %s ---\n", absPath)
		fmt.Println()

		result := signFile(fingerprint, passphrase, absPath, signMode)
		results = append(results, result)

		if result.Status == StatusError {
			fmt.Printf("  [ERROR] Ошибка при подписи файла: %s\n", result.ErrMsg)
		}

	} else if opts.FolderPath != "" {
		absPath, err := filepath.Abs(opts.FolderPath)
		if err != nil {
			fmt.Printf("[ERROR] Не удалось определить абсолютный путь к директории: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("--- Рекурсивное подписание директории: %s ---\n", absPath)
		fmt.Println()

		results = signFolder(fingerprint, passphrase, absPath, signMode)
	}

	printSeparator()
	printSignSummary(results)

	offerInitramfsUpdate()

	//  генерация отчёта
	generateSignReport(fingerprint, keySource, signMode, results)
}

func offerInitramfsUpdate() {
	fmt.Println()
	fmt.Println(strings.Repeat("!", 64))
	fmt.Printf("  ВАЖНО: Публичный ключ добавлен в %s или %s.\n", digsigKeysDir, digsigXattrKeysDir)
	fmt.Println("  Чтобы ядро загрузило его при следующем старте, необходимо")
	fmt.Println("  пересобрать initramfs и перезагрузить систему.")
	fmt.Println(strings.Repeat("!", 64))
	fmt.Println()

	if !askYesNo("  Запустить update-initramfs -u -k all прямо сейчас?") {
		fmt.Println()
		fmt.Println("  [WARNING] Не забудьте выполнить вручную:")
		fmt.Println("    sudo update-initramfs -u -k all && sudo reboot")
		fmt.Println()
		return
	}

	fmt.Println()
	fmt.Println("  [INFO] Запуск update-initramfs -u -k all ...")
	fmt.Println("  [INFO] Это может занять некоторое время...")

	result := utils.Run("update-initramfs", "-u", "-k", "all")
	if result.Success() {
		fmt.Println("  [SUCCESS] initramfs успешно пересобран.")
		fmt.Println()
		fmt.Println(strings.Repeat("!", 64))
		fmt.Println("  Для применения изменений необходима перезагрузка.")
		fmt.Println(strings.Repeat("!", 64))
		fmt.Println()
		if askYesNo("  Перезагрузить систему сейчас?") {
			fmt.Println("  [INFO] Перезагрузка...")
			utils.Run("reboot")
		} else {
			fmt.Println("  [WARNING] Не забудьте перезагрузиться: sudo reboot")
		}
	} else {
		fmt.Printf("  [ERROR] update-initramfs завершился с ошибкой: %s\n", result.Stderr)
		fmt.Println("  [WARNING] Выполните вручную: sudo update-initramfs -u -k all && sudo reboot")
	}
}

func generateGOSTKey(keyDir string) (fingerprint, passphrase string, err error) {
	reader := bufio.NewReader(os.Stdin)

	// имя владельца
	fmt.Print("  [INPUT] Имя владельца ключа (по умолчанию «ZPS Auto Key»): ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = "ZPS Auto Key"
	}

	// email владельца
	fmt.Print("  [INPUT] Email владельца (по умолчанию «zps@localhost»): ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)
	if email == "" {
		email = "zps@localhost"
	}

	// срок действия ключа
	fmt.Print("  [INPUT] Срок действия ключа в днях (0 = бессрочно; по умолчанию 0): ")
	expiryStr, _ := reader.ReadString('\n')
	expiryStr = strings.TrimSpace(expiryStr)
	expiryDays := 0
	if expiryStr != "" {
		if d, err := strconv.Atoi(expiryStr); err == nil && d >= 0 {
			expiryDays = d
		} else {
			fmt.Println("  [WARNING] Некорректное значение срока — используется 0 (бессрочно).")
		}
	}

	// фраза ключа
	fmt.Println()
	fmt.Println("  [INFO] Введите passphrase для защиты ключа. Он потребуется при каждом")
	fmt.Println("         подписании файлов. Значение не выводится в консоль и не пишется в отчёты.")
	keyPassphrase := readSecretLine("  [INPUT] Passphrase (обязателен): ")
	if keyPassphrase == "" {
		return "", "", fmt.Errorf(
			"passphrase не может быть пустым: bsign-integrator требует непустое значение --passphrase=PASS",
		)
	}

	expireDate := "0"
	if expiryDays > 0 {
		expireDate = fmt.Sprintf("%dd", expiryDays)
	}

	fmt.Println()
	fmt.Printf("  [INFO] Параметры ключа: имя=%q, email=%q, срок=%s\n", name, email, expireDate)

	beforeFPs := listSecretKeyFingerprints()

	batchContent := fmt.Sprintf(
		"%%echo Generating GOST R 34.10-2012 key\n"+
			"Key-Type: GOST_R34.10-2012\n"+
			"Key-Usage: sign\n"+
			"Name-Real: %s\n"+
			"Name-Comment: Generated by go_zps\n"+
			"Name-Email: %s\n"+
			"Expire-Date: %s\n"+
			"Passphrase: %s\n"+
			"%%commit\n"+
			"%%echo done\n",
		name, email, expireDate, keyPassphrase,
	)

	fmt.Println("  [INFO] Запуск gpg --batch --gen-key ...")
	result := utils.RunWithInput("gpg --batch --gen-key <stdin>", []byte(batchContent), "gpg", "--batch", "--gen-key")
	if !result.Success() {
		return "", "", fmt.Errorf(
			"gpg --batch --gen-key завершился с ошибкой (код %d):\n  stdout: %s\n  stderr: %s",
			result.ExitCode, result.Stdout, result.Stderr,
		)
	}

	afterFPs := listSecretKeyFingerprints()
	newFP := findNewFingerprint(beforeFPs, afterFPs)
	if newFP == "" {
		return "", "", fmt.Errorf(
			"ключ был создан, но не удалось автоматически определить его fingerprint.\n" +
				"  Выполните: gpg --list-secret-keys --with-fingerprint",
		)
	}

	if err := exportPublicKey(newFP, keyDir); err != nil {
		fmt.Printf("  [WARNING] Не удалось экспортировать публичный ключ в %s: %v\n", keyDir, err)
		fmt.Printf("  [WARNING] Выполните экспорт вручную: gpg --export <fingerprint> > %s/my_key.gpg\n", keyDir)
	}

	return newFP, keyPassphrase, nil
}

func importKey(keyPath string, keyDir string) (fingerprint, passphrase string, err error) {
	// проверка существования файла
	if _, statErr := os.Stat(keyPath); statErr != nil {
		return "", "", fmt.Errorf("файл ключа не найден: %s", keyPath)
	}

	beforeFPs := listAllKeyFingerprints()

	fmt.Printf("  [INFO] Импорт ключа из файла: %s\n", keyPath)
	result := utils.Run("gpg", "--import", keyPath)
	if !result.Success() {
		return "", "", fmt.Errorf("gpg --import завершился с ошибкой:\n  %s", result.Stderr)
	}

	//  fingerprint импортированного ключа
	afterFPs := listAllKeyFingerprints()
	newFP := findNewFingerprint(beforeFPs, afterFPs)

	if newFP == "" {
		fmt.Println("  [INFO] Ключ уже присутствует в связке GPG. Определяем fingerprint из файла...")
		fp, fpErr := getFingerprintFromFile(keyPath)
		if fpErr != nil {
			return "", "", fmt.Errorf(
				"ключ уже импортирован, но не удалось определить fingerprint: %v\n"+
					"  Выполните вручную: gpg --list-keys --with-fingerprint",
				fpErr,
			)
		}
		newFP = fp
		fmt.Printf("  [INFO] Fingerprint: %s\n", newFP)
	}

	fmt.Println()
	passphrase = readSecretLine("  [INPUT] Passphrase ключа (Enter если ключ без пароля): ")

	if exportErr := exportPublicKey(newFP, keyDir); exportErr != nil {
		fmt.Printf("  [WARNING] Не удалось экспортировать публичный ключ в %s: %v\n", keyDir, exportErr)
	} else {
		fmt.Printf("  [SUCCESS] Публичный ключ экспортирован в %s.\n", keyDir)
	}

	return newFP, passphrase, nil
}

func signFile(fingerprint, passphrase, filePath, signMode string) FileSignResult {
	result := FileSignResult{Path: filePath, SignatureType: signMode}

	info, err := os.Stat(filePath)
	if err != nil {
		result.Status = StatusError
		result.ErrMsg = fmt.Sprintf("файл недоступен: %v", err)
		fmt.Printf("  [ERROR] %s — файл недоступен: %v\n", filePath, err)
		return result
	}

	if info.IsDir() {
		result.Status = StatusSkipped
		result.ErrMsg = "является директорией"
		return result
	}

	if !isELF(filePath) {
		result.Status = StatusSkipped
		result.ErrMsg = "не является ELF-файлом (пропущен)"
		fmt.Printf("  [INFO] %s — не ELF, пропускается.\n", filePath)
		return result
	}

	signFlag := "-E"
	if signMode == "xattr" {
		signFlag = "-X"
	}

	fmt.Printf("  [INFO] Подпись (%s): %s\n", signFlag, filePath)
	args := []string{
		"-s",
		fmt.Sprintf("--key=%s", fingerprint),
		fmt.Sprintf("--passphrase=%s", passphrase),
		signFlag,
		filePath,
	}
	display := fmt.Sprintf(
		"bsign-integrator -s --key=%s --passphrase=<hidden> %s %s",
		fingerprint,
		signFlag,
		filePath,
	)
	r := utils.RunWithDisplay(display, "bsign-integrator", args...)

	if r.Success() {
		result.Status = StatusSuccess
		fmt.Printf("  [SUCCESS] Подписан: %s\n", filePath)
	} else {
		result.Status = StatusError
		result.ErrMsg = strings.TrimSpace(r.Stderr + " " + r.Stdout)
		fmt.Printf("  [ERROR] Ошибка подписи %s: %s\n", filePath, result.ErrMsg)
	}

	return result
}

func readSecretLine(prompt string) string {
	fmt.Print(prompt)
	disableTerminalEcho()
	defer enableTerminalEcho()

	reader := bufio.NewReader(os.Stdin)
	value, _ := reader.ReadString('\n')
	fmt.Println()
	return strings.TrimSpace(value)
}

func disableTerminalEcho() {
	_ = exec.Command("stty", "-echo").Run()
}

func enableTerminalEcho() {
	_ = exec.Command("stty", "echo").Run()
}

func signFolder(fingerprint, passphrase, folderPath, signMode string) []FileSignResult {
	var results []FileSignResult

	if _, err := os.Stat(folderPath); err != nil {
		fmt.Printf("  [ERROR] Директория недоступна: %v\n", err)
		return results
	}

	err := filepath.WalkDir(folderPath, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			results = append(results, FileSignResult{
				Path:   path,
				Status: StatusError,
				ErrMsg: walkErr.Error(),
			})
			fmt.Printf("  [ERROR] Не удалось обратиться к %s: %v\n", path, walkErr)
			return nil
		}

		if d.IsDir() {
			return nil
		}

		result := signFile(fingerprint, passphrase, path, signMode)
		results = append(results, result)
		return nil
	})

	if err != nil {
		fmt.Printf("  [ERROR] Ошибка обхода директории %s: %v\n", folderPath, err)
	}

	return results
}

func printSignSummary(results []FileSignResult) {
	var signed, skipped, errors int
	for _, r := range results {
		switch r.Status {
		case StatusSuccess:
			signed++
		case StatusSkipped:
			skipped++
		case StatusError:
			errors++
		}
	}

	printBanner("ИТОГИ ПОДПИСАНИЯ")
	fmt.Printf("  Обработано файлов : %d\n", len(results))
	fmt.Printf("  Подписано (ELF)   : %d\n", signed)
	fmt.Printf("  Пропущено (не ELF): %d\n", skipped)
	fmt.Printf("  Ошибок            : %d\n", errors)
	fmt.Println()

	if errors == 0 && signed > 0 {
		fmt.Println("  [SUCCESS] Все ELF-файлы успешно подписаны.")
	} else if errors == 0 && signed == 0 {
		fmt.Println("  [WARNING] ELF-файлы не найдены. Убедитесь, что указан верный путь.")
	} else {
		fmt.Printf("  [WARNING] Подписание завершено с ошибками (%d). Подробности — в отчёте.\n", errors)
	}
}

func isELF(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	magic := make([]byte, 4)
	n, err := f.Read(magic)
	if err != nil || n < 4 {
		return false
	}

	return magic[0] == 0x7f && magic[1] == 'E' && magic[2] == 'L' && magic[3] == 'F'
}

func exportPublicKey(fingerprint, targetDir string) error {
	timestamp := time.Now().Format("20060102_150405")
	keyName := fmt.Sprintf("zps_tool_%s.gpg", timestamp)
	keyPath := filepath.Join(targetDir, keyName)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("создание каталога %s: %v", targetDir, err)
	}

	data, err := utils.RunCapture("gpg", "--export", fingerprint)
	if err != nil {
		return fmt.Errorf("gpg --export: %v", err)
	}
	if len(data) == 0 {
		return fmt.Errorf("gpg --export вернул пустой результат для fingerprint=%s", fingerprint)
	}

	if err := os.WriteFile(keyPath, data, 0644); err != nil {
		return fmt.Errorf("запись в %s: %v", keyPath, err)
	}

	fmt.Printf("  [SUCCESS] Публичный ключ сохранён: %s\n", keyPath)
	return nil
}

func listSecretKeyFingerprints() []string {
	result := utils.RunSilent(
		"gpg", "--list-secret-keys", "--with-colons", "--with-fingerprint",
	)
	return parseFingerprints(result.Stdout)
}

func listAllKeyFingerprints() []string {
	result := utils.RunSilent(
		"gpg", "--list-keys", "--with-colons", "--with-fingerprint",
	)
	return parseFingerprints(result.Stdout)
}

func parseFingerprints(output string) []string {
	var fps []string
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "fpr:") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) >= 10 && parts[9] != "" {
			fps = append(fps, parts[9])
		}
	}
	return fps
}

func findNewFingerprint(before, after []string) string {
	existing := make(map[string]struct{}, len(before))
	for _, fp := range before {
		existing[fp] = struct{}{}
	}
	for _, fp := range after {
		if _, found := existing[fp]; !found {
			return fp
		}
	}
	return ""
}

func getFingerprintFromFile(keyPath string) (string, error) {
	result := utils.RunSilent(
		"gpg", "--with-colons", "--import-options", "show-only", "--import", keyPath,
	)
	fps := parseFingerprints(result.Stdout)
	if len(fps) > 0 {
		return fps[0], nil
	}

	result = utils.RunSilent(
		"gpg", "--with-colons", "--with-fingerprint",
		"--no-default-keyring", "--keyring", keyPath,
	)
	fps = parseFingerprints(result.Stdout)
	if len(fps) > 0 {
		return fps[0], nil
	}

	return "", fmt.Errorf("не удалось определить fingerprint из файла %s", keyPath)
}
