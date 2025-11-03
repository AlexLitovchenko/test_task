package packer

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"test_package/pkg/models"
)

// Pack создает архив из файлов согласно конфигурации пакета
func Pack(config *models.PacketConfig, outputPath string) error {
	// Создаем архив
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create archive: %w", err)
	}
	defer file.Close()

	gzw := gzip.NewWriter(file)
	defer gzw.Close()

	tw := tar.NewWriter(gzw)
	defer tw.Close()

	// Собираем все файлы согласно targets
	filesToAdd := make(map[string]bool) // для избежания дубликатов

	for _, target := range config.Targets {
		var targetPath string
		if target.Path != "" {
			targetPath = target.Path
		} else {
			// Если path пустой, пропускаем этот target
			continue
		}

		targetWithPath := target
		targetWithPath.Path = targetPath

		matches, err := findFiles(targetWithPath)
		if err != nil {
			return fmt.Errorf("failed to find files for target %s: %w", targetPath, err)
		}

		for _, match := range matches {
			if !filesToAdd[match] {
				filesToAdd[match] = true
				if err := addFileToArchive(tw, match); err != nil {
					return fmt.Errorf("failed to add file %s to archive: %w", match, err)
				}
			}
		}
	}

	// Добавляем метаданные пакета
	metadata := map[string]interface{}{
		"name":    config.Name,
		"version": config.Version,
		"packets": config.Packets,
	}

	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	metadataHeader := &tar.Header{
		Name: ".package.json",
		Mode: 0644,
		Size: int64(len(metadataJSON)),
	}

	if err := tw.WriteHeader(metadataHeader); err != nil {
		return fmt.Errorf("failed to write metadata header: %w", err)
	}

	if _, err := tw.Write(metadataJSON); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	return nil
}

// findFiles находит файлы по паттерну с учетом исключений
func findFiles(target models.Target) ([]string, error) {
	var files []string

	matches, err := filepath.Glob(target.Path)
	if err != nil {
		return nil, err
	}

	for _, match := range matches {
		info, err := os.Stat(match)
		if err != nil {
			continue
		}

		if info.IsDir() {
			// Если это директория, ищем все файлы внутри
			err := filepath.Walk(match, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					// Проверяем исключения
					if shouldExclude(path, target.Exclude) {
						return nil
					}
					files = append(files, path)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			// Проверяем исключения для файла
			if !shouldExclude(match, target.Exclude) {
				files = append(files, match)
			}
		}
	}

	return files, nil
}

// shouldExclude проверяет, должен ли файл быть исключен
func shouldExclude(path string, excludePatterns []string) bool {
	for _, pattern := range excludePatterns {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err != nil {
			continue
		}
		if matched {
			return true
		}

		// Также проверяем полный путь
		matched, err = filepath.Match(pattern, path)
		if err == nil && matched {
			return true
		}
	}
	return false
}

// addFileToArchive добавляет файл в tar архив
func addFileToArchive(tw *tar.Writer, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}

	header.Name = filePath

	if err := tw.WriteHeader(header); err != nil {
		return err
	}

	_, err = io.Copy(tw, file)
	return err
}

// Unpack распаковывает архив
func Unpack(archivePath string, outputDir string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer file.Close()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read archive: %w", err)
		}

		target := filepath.Join(outputDir, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return fmt.Errorf("failed to create directory for file: %w", err)
			}

			outFile, err := os.Create(target)
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}

			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return fmt.Errorf("failed to write file: %w", err)
			}

			outFile.Close()
			os.Chmod(target, os.FileMode(header.Mode))
		}
	}

	return nil
}

// ReadPackageMetadata читает метаданные из распакованного пакета
func ReadPackageMetadata(packageDir string) (*models.PacketMetadata, error) {
	metadataPath := filepath.Join(packageDir, ".package.json")
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata: %w", err)
	}

	var metadata models.PacketMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &metadata, nil
}
