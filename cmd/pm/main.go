package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"test_package/pkg/config"
	"test_package/pkg/packer"
	"test_package/pkg/parser"
	"test_package/pkg/repository"
	"test_package/pkg/ssh"

	"github.com/jessevdk/go-flags"
)

var opts struct {
	ConfigPath  string `long:"config" description:"Path to config file (pm.config.json/yaml)"`
	SSHHost     string `long:"ssh-host" description:"SSH server host (overrides config)"`
	SSHPort     string `long:"ssh-port" description:"SSH server port (overrides config)"`
	SSHUser     string `long:"ssh-user" description:"SSH username (overrides config)"`
	SSHPassword string `long:"ssh-password" description:"SSH password (overrides config)"`
	SSHKey      string `long:"ssh-key" description:"Path to SSH private key (overrides config)"`
	RemoteDir   string `long:"remote-dir" description:"Remote directory for packages (overrides config)"`
	LocalDir    string `long:"local-dir" description:"Local directory for packages (overrides config)"`
}

type CreateCommand struct {
	Args struct {
		ConfigPath string `positional-arg-name:"config" required:"yes" description:"Path to packet.json or packet.yaml"`
	} `positional-args:"yes"`
}

type UpdateCommand struct {
	Args struct {
		ConfigPath string `positional-arg-name:"config" required:"yes" description:"Path to packages.json or packages.yaml"`
	} `positional-args:"yes"`
}

func (cmd *CreateCommand) Execute(args []string) error {
	configPath := cmd.Args.ConfigPath
	fmt.Printf("Creating package from %s...\n", configPath)

	// Загружаем SSH конфигурацию
	appConfig, err := loadAppConfig()
	if err != nil {
		return fmt.Errorf("failed to load app config: %w", err)
	}

	// Загружаем конфигурацию пакета
	config, err := parser.LoadPacketConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load packet config: %w", err)
	}

	// Создаем архив
	archiveName := fmt.Sprintf("%s-%s.tar.gz", config.Name, config.Version)
	archivePath := filepath.Join(appConfig.LocalDir, archiveName)

	// Создаем локальную директорию если нужно
	if err := os.MkdirAll(appConfig.LocalDir, 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	if err := packer.Pack(config, archivePath); err != nil {
		return fmt.Errorf("failed to pack: %w", err)
	}

	fmt.Printf("Package created: %s\n", archivePath)

	// Загружаем на сервер если указаны SSH параметры
	if appConfig.SSHHost != "" {
		fmt.Println("Uploading to SSH server...")
		sshConfig := ssh.Config{
			Host:     appConfig.SSHHost,
			Port:     appConfig.SSHPort,
			User:     appConfig.SSHUser,
			Password: appConfig.SSHPassword,
			KeyPath:  appConfig.SSHKey,
		}

		client, err := ssh.Connect(sshConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SSH server: %w", err)
		}
		defer client.Close()

		remotePath := filepath.Join(appConfig.RemoteDir, archiveName)
		if err := client.Upload(archivePath, remotePath); err != nil {
			return fmt.Errorf("failed to upload: %w", err)
		}

		fmt.Printf("Package uploaded to: %s\n", remotePath)
	}

	return nil
}

func (cmd *UpdateCommand) Execute(args []string) error {
	configPath := cmd.Args.ConfigPath
	fmt.Printf("Updating packages from %s...\n", configPath)

	// Загружаем SSH конфигурацию
	appConfig, err := loadAppConfig()
	if err != nil {
		return fmt.Errorf("failed to load app config: %w", err)
	}

	// Проверяем SSH конфигурацию
	if appConfig.SSHHost == "" {
		return fmt.Errorf("SSH host is required for update command (specify in config file or via --ssh-host)")
	}

	// Загружаем конфигурацию пакетов
	pkgConfig, err := parser.LoadPackagesConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load packages config: %w", err)
	}

	sshConfig := ssh.Config{
		Host:     appConfig.SSHHost,
		Port:     appConfig.SSHPort,
		User:     appConfig.SSHUser,
		Password: appConfig.SSHPassword,
		KeyPath:  appConfig.SSHKey,
	}

	client, err := ssh.Connect(sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to SSH server: %w", err)
	}
	defer client.Close()

	// Создаем локальную директорию для пакетов
	if err := os.MkdirAll(appConfig.LocalDir, 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	// Используем репозиторий для управления пакетами
	repo := repository.New(client, appConfig.RemoteDir, appConfig.LocalDir)

	// Обрабатываем каждый пакет
	for _, pkg := range pkgConfig.Packages {
		fmt.Printf("Processing package: %s", pkg.Name)
		if pkg.Version != "" {
			fmt.Printf(" (version: %s)", pkg.Version)
		}
		fmt.Println()

		// Находим подходящую версию на сервере
		pkgPath, err := repo.FindPackage(pkg.Name, pkg.Version)
		if err != nil {
			fmt.Printf("Warning: failed to find package %s: %v\n", pkg.Name, err)
			continue
		}

		// Скачиваем архив
		localArchivePath := filepath.Join(appConfig.LocalDir, filepath.Base(pkgPath))
		if err := client.Download(pkgPath, localArchivePath); err != nil {
			fmt.Printf("Warning: failed to download package %s: %v\n", pkg.Name, err)
			continue
		}

		// Распаковываем
		extractDir := filepath.Join(appConfig.LocalDir, pkg.Name)
		if err := packer.Unpack(localArchivePath, extractDir); err != nil {
			fmt.Printf("Warning: failed to unpack package %s: %v\n", pkg.Name, err)
			continue
		}

		fmt.Printf("Package %s installed successfully\n", pkg.Name)
	}

	return nil
}

// loadAppConfig загружает конфигурацию приложения
func loadAppConfig() (*config.Config, error) {
	var appConfig *config.Config
	var err error

	// Пытаемся загрузить из указанного файла или стандартных путей
	if opts.ConfigPath != "" {
		appConfig, err = config.Load(opts.ConfigPath)
		if err != nil {
			return nil, err
		}
	} else {
		// Пытаемся загрузить из стандартных путей (не критично если не найдено)
		appConfig, err = config.LoadFromDefaultPaths()
		if err != nil {
			// Если не найден - создаем пустой конфиг
			appConfig = &config.Config{}
		}
	}

	// Устанавливаем значения по умолчанию
	appConfig.Defaults()

	// Создаем конфиг из флагов командной строки (имеет приоритет)
	flagsConfig := &config.Config{
		SSHHost:     opts.SSHHost,
		SSHPort:     opts.SSHPort,
		SSHUser:     opts.SSHUser,
		SSHPassword: opts.SSHPassword,
		SSHKey:      opts.SSHKey,
		RemoteDir:   opts.RemoteDir,
		LocalDir:    opts.LocalDir,
	}

	// Объединяем конфиги (флаги имеют приоритет)
	appConfig.Merge(flagsConfig)

	return appConfig, nil
}

func main() {
	parser := flags.NewParser(&opts, flags.Default)
	parser.AddCommand("create", "Create package from config", "", &CreateCommand{})
	parser.AddCommand("update", "Update packages from config", "", &UpdateCommand{})

	if _, err := parser.Parse(); err != nil {
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		}
		log.Fatal(err)
	}
}
