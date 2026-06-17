package main

// Main entry point for zps_tool CLI

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/stakingsnakes/astra_zps_tool/internal/zps"
)

const (
	toolName    = "zps_tool"
	toolVersion = "1.0.0"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	subcommand := os.Args[1]

	// команды не требующие root и проверки ОС
	switch subcommand {
	case "--help", "-h", "help":
		printHelp()
		return
	case "--version", "-v", "version":
		fmt.Printf("%s версия %s\n", toolName, toolVersion)
		return
	}

	checkRoot()
	checkAstraLinux()

	switch subcommand {
	case "configure":
		zps.RunConfigure()

	case "sign":
		runSign(os.Args[2:])

	default:
		fmt.Printf("[ERROR] Неизвестная команда: %q\n", subcommand)
		fmt.Println("[INFO]  Выполните ./zps_tool --help для просмотра справки.")
		os.Exit(1)
	}
}

func runSign(args []string) {
	fs := flag.NewFlagSet("sign", flag.ExitOnError)

	genKey := fs.Bool("gen-key", false, "Сгенерировать новый GOST R34.10-2012 ключ")
	keyPath := fs.String("key", "", "Путь к существующему GPG-ключу (.gpg)")
	filePath := fs.String("file", "", "Путь к ELF-файлу для подписи")
	folderPath := fs.String("folder", "", "Путь к директории для рекурсивного подписания ELF-файлов")
	xattr := fs.Bool("xattr", false, "Подписывать ELF-файлы в расширенных атрибутах ФС")

	_ = fs.Parse(args)

	if !*genKey && *keyPath == "" {
		fmt.Println("[ERROR] Укажите источник ключа: --gen-key или --key /путь/к/ключу.gpg")
		os.Exit(1)
	}
	if *genKey && *keyPath != "" {
		fmt.Println("[ERROR] Флаги --gen-key и --key взаимоисключающие. Используйте один из них.")
		os.Exit(1)
	}

	if *filePath == "" && *folderPath == "" {
		fmt.Println("[ERROR] Укажите цель подписи: --file /путь/к/файлу или --folder /путь/к/папке")
		os.Exit(1)
	}
	if *filePath != "" && *folderPath != "" {
		fmt.Println("[ERROR] Флаги --file и --folder взаимоисключающие. Используйте один из них.")
		os.Exit(1)
	}

	opts := zps.SignOptions{
		GenKey:     *genKey,
		KeyPath:    *keyPath,
		FilePath:   *filePath,
		FolderPath: *folderPath,
		Xattr:      *xattr,
	}

	zps.RunSign(opts)
}

func checkRoot() {
	if os.Getuid() != 0 {
		fmt.Printf("[ERROR] Утилита %s должна запускаться с правами суперпользователя.\n", toolName)
		fmt.Println("[INFO]  Используйте: sudo ./zps_tool <команда>")
		os.Exit(1)
	}
}

func checkAstraLinux() {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		fmt.Printf("[ERROR] Не удалось определить операционную систему: %v\n", err)
		os.Exit(1)
	}

	content := strings.ToLower(string(data))

	if !strings.Contains(content, "ID=\"astra\"") && !strings.Contains(content, "VARIANT_ID=\"se\"") {
		fmt.Println("[ERROR] Утилита предназначена только для Astra Linux SE.")
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`
ИСПОЛЬЗОВАНИЕ:
  sudo ./zps_tool <команда> [флаги]

КОМАНДЫ:
  configure     Настройка Замкнутой программной среды (ЗПС)
                Выполняет все рекомендуемые шаги согласно документации
                Astra Linux SE и методическим документам ФСТЕК России

  sign          Подпись ELF-файлов ключами ГОСТ R34.10-2012

	  --gen-key             Сгенерировать новый ключ
	                        Запрашивает имя, email и срок действия
	                        Публичный ключ автоматически экспортируется в каталог
	                        проверки выбранного типа подписи

	  --key <путь>          Использовать существующий GPG-ключ (.gpg)
	                        Файл должен содержать секретный ключ для подписи

	  --file <путь>         Подписать один ELF-файл

	  --folder <путь>       Рекурсивно найти и подписать все ELF-файлы в директории
	                        Не-ELF файлы пропускаются

	  --xattr               Подписывать ELF-файлы через extended attributes
`)
}
