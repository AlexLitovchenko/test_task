# Package Manager (PM)

Пакетный менеджер на Go для упаковки и распространения файлов через SSH.

## Возможности

- Упаковка файлов в архив (tar.gz) согласно конфигурации
- Загрузка пакетов на сервер по SSH
- Скачивание и установка пакетов с сервера по SSH
- Поддержка версионирования пакетов с операторами сравнения (>=, <=, >, <, ==)
- Поддержка JSON и YAML конфигурационных файлов
- Поддержка масок файлов и исключений

## Установка

```bash
go build -o pm cmd/pm/main.go
```

## Конфигурация

Конфигурацию SSH можно вынести в отдельный файл. Поддерживаются следующие пути (по порядку приоритета):

1. Файл, указанный через флаг `--config`
2. `./pm.config.json` или `./config/pm.config.json` в текущей директории
3. `~/.pm/config.json` в домашней директории

**Примечание:** Конфигурационные файлы приложения поддерживают только формат JSON.

Параметры из командной строки имеют приоритет над конфигурационным файлом.

### Формат конфигурационного файла (pm.config.json)

```json
{
  "ssh-host": "example.com",
  "ssh-port": "22",
  "ssh-user": "deploy",
  "ssh-key": "~/.ssh/id_rsa",
  "remote-dir": "/var/packages",
  "local-dir": "./packages"
}
```

## Использование

### Командная строка

PM предоставляет две основные команды:

- `pm create` - создание пакета из конфигурации
- `pm update` - установка пакетов с сервера

### Создание пакета

```bash
pm create ./packet.json
pm create ./packet.yaml
```

**Опции:**
- `--config` - Путь к конфигурационному файлу приложения
- `--ssh-host` - SSH хост сервера (переопределяет конфиг)
- `--ssh-port` - SSH порт (переопределяет конфиг)
- `--ssh-user` - SSH пользователь (переопределяет конфиг)
- `--ssh-password` - SSH пароль (переопределяет конфиг)
- `--ssh-key` - Путь к SSH приватному ключу (переопределяет конфиг)
- `--remote-dir` - Удаленная директория для пакетов (переопределяет конфиг)
- `--local-dir` - Локальная директория для пакетов (переопределяет конфиг)

**Примеры:**
```bash
# Базовое использование
pm create ./examples/packet.json

# С указанием конфигурационного файла
pm create ./examples/packet.json --config ./config/pm.config.json

# С переопределением параметров SSH
pm create ./examples/packet.json --ssh-host 185.161.64.102 --ssh-user root
```

**Справка:**
```bash
pm create --help
```

### Обновление/Установка пакетов

```bash
pm update ./packages.json
pm update ./packages.yaml
```

**Опции:** аналогичны команде `create`

**Примеры:**
```bash
# Базовое использование
pm update ./examples/packages.json

# С указанием конфигурационного файла
pm update ./examples/packages.json --config ./config/pm.config.json

# С переопределением параметров
pm update ./examples/packages.json --local-dir ./my_packages
```

**Справка:**
```bash
pm update --help
```

### Общая справка

```bash
pm --help
```

## Формат конфигурационных файлов

### packet.json / packet.yaml (для создания пакета)

Конфигурационные файлы пакетов поддерживают как JSON, так и YAML формат.

**JSON формат:**
```json
{
 "name": "packet-1",
 "ver": "1.10",
 "targets": [
  "./archive_this1/*.txt",
  {"path": "./archive_this2/*", "exclude": ["*.tmp"]}
 ],
 "packets": [
  {"name": "packet-3", "ver": "<=2.0"}
 ]
}
```

**YAML формат:**
```yaml
name: packet-1
ver: "1.10"
targets:
  - "./archive_this1/*.txt"
  - path: "./archive_this2/*"
    exclude:
      - "*.tmp"
packets:
  - name: packet-3
    ver: "<=2.0"
```

- `name` - имя пакета
- `ver` - версия пакета
- `targets` - массив путей к файлам. Может быть строкой (путь/маска) или объектом с полями:
  - `path` - путь или маска файлов
  - `exclude` - массив масок для исключения
- `packets` - опциональный массив зависимостей пакета

### packages.json / packages.yaml (для установки пакетов)

Конфигурационные файлы пакетов поддерживают как JSON, так и YAML формат.

**JSON формат:**
```json
{
 "packages": [
  {"name": "packet-1", "ver": ">=1.10"},
  {"name": "packet-2"},
  {"name": "packet-3", "ver": "<=1.10"}
 ]
}
```

**YAML формат:**
```yaml
packages:
  - name: packet-1
    ver: ">=1.10"
  - name: packet-2
  - name: packet-3
    ver: "<=1.10"
```

- `packages` - массив пакетов для установки
  - `name` - имя пакета (обязательно)
  - `ver` - опциональное ограничение версии (>=, <=, >, <, ==)

## Операторы версий

Поддерживаются следующие операторы:
- `>=` - больше или равно
- `<=` - меньше или равно
- `>` - больше
- `<` - меньше
- `==` - равно (можно не указывать, используется по умолчанию)

## Примеры

### Создание пакета без загрузки на сервер

```bash
pm create ./packet.json
```

### Создание пакета с загрузкой на сервер

```bash
pm create ./packet.json --ssh-host myserver.com --ssh-user deploy --ssh-key ~/.ssh/deploy_key --remote-dir /var/packages
```

### Установка пакетов

```bash
pm update ./packages.json --ssh-host myserver.com --ssh-user deploy --ssh-key ~/.ssh/deploy_key --local-dir ./installed_packages
```

## Структура проекта

```
.
├── cmd/pm/main.go          # CLI приложение
├── config/                 # Примеры конфигурационных файлов приложения (только JSON)
│   └── pm.config.json
├── examples/               # Примеры конфигураций пакетов (JSON и YAML)
│   ├── packet.json
│   ├── packet.yaml
│   ├── packages.json
│   └── packages.yaml
└── pkg/
    ├── models/            # Модели данных
    ├── parser/            # Парсер JSON/YAML
    ├── packer/            # Упаковка/распаковка архивов
    ├── ssh/               # SSH клиент
    ├── version/           # Система версионирования
    ├── repository/        # Управление репозиторием пакетов
    └── config/            # Управление конфигурацией приложения
```

## Зависимости

- `github.com/jessevdk/go-flags` - парсинг командной строки
- `gopkg.in/yaml.v3` - поддержка YAML
- `golang.org/x/crypto/ssh` - SSH клиент
- `github.com/pkg/sftp` - SFTP для передачи файлов

