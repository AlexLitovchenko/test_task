package ssh

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// Client представляет SSH клиент
type Client struct {
	sshClient  *ssh.Client
	sftpClient *sftp.Client
	agentConn  net.Conn
}

// Config представляет конфигурацию SSH подключения
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	KeyPath  string
}

// Connect устанавливает SSH соединение
func Connect(config Config) (*Client, error) {
	authMethods := []ssh.AuthMethod{}

	// Приоритет 1: SSH агент (если доступен - используем его, как делает стандартный SSH)
	var agentConn net.Conn
	if sshAgent := os.Getenv("SSH_AUTH_SOCK"); sshAgent != "" {
		if conn, err := net.Dial("unix", sshAgent); err == nil {
			agentConn = conn
			sshAgentClient := agent.NewClient(agentConn)
			// Используем callback - SSH библиотека будет вызывать его при необходимости
			// Но проверяем, что агент содержит ключи
			signers, err := sshAgentClient.Signers()
			if err == nil && len(signers) > 0 {
				authMethods = append(authMethods, ssh.PublicKeys(signers...))
			} else {
				// Если агент пуст, все равно пробуем callback (на случай если ключи добавятся позже)
				authMethods = append(authMethods, ssh.PublicKeysCallback(sshAgentClient.Signers))
			}
		}
	}

	// Приоритет 2: Явно указанный ключ
	if config.KeyPath != "" {
		// Разворачиваем ~ в домашнюю директорию
		keyPath := config.KeyPath
		if strings.HasPrefix(keyPath, "~/") {
			homeDir, err := os.UserHomeDir()
			if err == nil {
				keyPath = filepath.Join(homeDir, keyPath[2:])
			}
		}

		if key, err := os.ReadFile(keyPath); err == nil {
			if signer, err := ssh.ParsePrivateKey(key); err == nil {
				authMethods = append(authMethods, ssh.PublicKeys(signer))
			}
		}
	}

	// Приоритет 3: Стандартные ключи из ~/.ssh/ (как делает стандартный SSH клиент)
	// Пробуем их всегда, даже если агент доступен (как делает ssh)
	homeDir, err := os.UserHomeDir()
	if err == nil {
		// Порядок как в стандартном SSH клиенте
		defaultKeys := []string{
			filepath.Join(homeDir, ".ssh", "id_rsa"),     // type 0 - первый
			filepath.Join(homeDir, ".ssh", "id_ed25519"), // type 3
			filepath.Join(homeDir, ".ssh", "id_ecdsa"),
			filepath.Join(homeDir, ".ssh", "id_dsa"),
		}

		for _, keyPath := range defaultKeys {
			if info, err := os.Stat(keyPath); err == nil && !info.IsDir() {
				if key, err := os.ReadFile(keyPath); err == nil {
					// Пытаемся парсить без пароля
					signer, err := ssh.ParsePrivateKey(key)
					if err == nil {
						authMethods = append(authMethods, ssh.PublicKeys(signer))
						// Не прерываем цикл - добавляем все доступные ключи
					}
				}
			}
		}
	}

	// Приоритет 4: Пароль
	if config.Password != "" {
		authMethods = append(authMethods, ssh.Password(config.Password))
	}

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("no authentication method provided. Try: 1) ssh-add your key, 2) specify --ssh-key, or 3) provide --ssh-password")
	}

	// Диагностика: выводим сколько методов найдено
	// fmt.Printf("DEBUG: Found %d authentication methods\n", len(authMethods))

	sshConfig := &ssh.ClientConfig{
		User:            config.User,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // В продакшене использовать ssh.FixedHostKey
	}

	addr := fmt.Sprintf("%s:%s", config.Host, config.Port)
	if config.Port == "" {
		addr = fmt.Sprintf("%s:22", config.Host)
	}

	conn, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		// Закрываем соединение с агентом при ошибке
		if agentConn != nil {
			agentConn.Close()
		}
		return nil, fmt.Errorf("failed to dial (tried %d auth methods): %w", len(authMethods), err)
	}

	sftpClient, err := sftp.NewClient(conn)
	if err != nil {
		conn.Close()
		if agentConn != nil {
			agentConn.Close()
		}
		return nil, fmt.Errorf("failed to create sftp client: %w", err)
	}

	// Сохраняем соединение с агентом в клиенте для закрытия при завершении
	return &Client{
		sshClient:  conn,
		sftpClient: sftpClient,
		agentConn:  agentConn, // Сохраняем для закрытия
	}, nil
}

// Close закрывает соединение
func (c *Client) Close() error {
	if c.sftpClient != nil {
		c.sftpClient.Close()
	}
	if c.sshClient != nil {
		c.sshClient.Close()
	}
	if c.agentConn != nil {
		c.agentConn.Close()
	}
	return nil
}

// Upload загружает файл на сервер
func (c *Client) Upload(localPath, remotePath string) error {
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	// Создаем директорию на сервере если нужно
	remoteDir := filepath.Dir(remotePath)
	if err := c.sftpClient.MkdirAll(remoteDir); err != nil {
		return fmt.Errorf("failed to create remote directory: %w", err)
	}

	remoteFile, err := c.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	written, err := io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Проверяем, что файл действительно записан
	if written == 0 {
		return fmt.Errorf("file was uploaded but size is 0 bytes")
	}

	return nil
}

// Download скачивает файл с сервера
func (c *Client) Download(remotePath, localPath string) error {
	remoteFile, err := c.sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	// Создаем локальную директорию если нужно
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer localFile.Close()

	if _, err := io.Copy(localFile, remoteFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// ListFiles возвращает список файлов в директории
func (c *Client) ListFiles(remotePath string) ([]string, error) {
	files, err := c.sftpClient.ReadDir(remotePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	var fileNames []string
	for _, file := range files {
		if !file.IsDir() {
			fileNames = append(fileNames, filepath.Join(remotePath, file.Name()))
		}
	}

	return fileNames, nil
}
