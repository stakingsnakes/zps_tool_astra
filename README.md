<h2 align="center">
    <a href="https://github.com/stakingsnakes/zps-tool" target="_blank">
        <img height="220" alt="zps-tool" src="./assets/logo.png" />
    </a>
    <br>
    Автоматизация настройки Замкнутой Программной Среды (ЗПС) в Astra Linux Special Edition
</h2>

zps-tool — инструмент, что предоставляет возможность автоматизировать процесс настройки Замкнутой Программной Среды (ЗПС) в Astra Linux редакции (версии) Special Edition (SE).

Более подробная информация о ЗПС предоставленна в оф. документации на [сайте справочника](https://wiki.astralinux.ru/pages/viewpage.action?pageId=41190634) поставщика дистрибутива. В ней можно более подробно познакомится о том что такое ЗПС, его настройки и тд.

___

### Сборка

Для корректной сборки утилиты выполните:
```sh
GOOS=linux GOARCH=amd64 go build -o zps_tool ./cmd/main.go
```

---

## Подпись ELF-файлов (команда `sign`)

### Схема 1 — Генерация нового ключа ГОСТ

```bash
sudo ./zps_tool sign --gen-key --file /path/to/binary
sudo ./zps_tool sign --gen-key --xattr --file /path/to/binary
```

**Процесс:**
1. Интерактивный запрос имени и email владельца ключа
2. Запрос срока действия (0 = бессрочно)
3. Генерация ключа GOST R 34.10-2012 256 бит через `gpg --batch --gen-key`
4. Экспорт публичного ключа:
   - для встроенной ELF-подписи — в `/etc/digsig/keys/zps_tool_<timestamp>.gpg`
   - для xattr-подписи — в `/etc/digsig/xattr_keys/zps_tool_<timestamp>.gpg`
5. Подпись файла:
   - встроенная ELF: `bsign-integrator -s -E -k=<fingerprint> /path/to/binary`
   - xattr: `bsign-integrator -s -X -k=<fingerprint> /path/to/binary`

### Схема 2 — Использование существующего ключа организации

```bash
sudo ./zps_tool sign --key /path/to/org_key.gpg --file /path/to/binary
sudo ./zps_tool sign --key /path/to/org_key.gpg --xattr --file /path/to/binary
```

**Процесс:**
1. Импорт ключа в системную связку: `gpg --import /path/to/org_key.gpg`
2. Экспорт публичного ключа в каталог проверки выбранного типа подписи
3. Подпись файла: `bsign-integrator -s -E|-X -k=<fingerprint> /path/to/binary`

> **Требование к файлу ключа:** файл должен содержать **секретный ключ** ГОСТ,
> так как именно он используется для формирования ЭЦП.
> Публичный ключ экспортируется в `/etc/digsig/keys/` для встроенной ELF-подписи
> или в `/etc/digsig/xattr_keys/` для xattr-подписи.

### Схема 3 — Рекурсивное подписание директории

```bash
sudo ./zps_tool sign --key /path/to/org_key.gpg --folder /opt/myapp/bin
sudo ./zps_tool sign --key /path/to/org_key.gpg --xattr --folder /opt/myapp/bin
```

**Процесс:**
1. Рекурсивный обход всех файлов в директории
2. Определение ELF-файлов по магическому числу (`7f 45 4c 46`). [Подробнее об этом](https://refspecs.linuxfoundation.org/LSB_3.1.0/LSB-Core-IA32/LSB-Core-IA32/elfheader.html)
3. Подпись каждого ELF-файла
4. Итоговая статистика: подписано / пропущено / ошибок


## Отчёты

После каждого выполнения `configure` и `sign` утилита автоматически
генерирует два файла отчёта в текущей рабочей директории:

| Файл | Содержимое |
|------|------------|
| `report_configure_<timestamp>.json` | Полная машиночитаемая информация о шагах настройки |
| `report_configure_<timestamp>.md` | Наглядный Markdown-отчёт для документирования |
| `report_sign_<timestamp>.json` | Информация о подписанных файлах и ключе |
| `report_sign_<timestamp>.md` | Markdown-отчёт с результатами подписания |

---
