package repository

import (
	"fmt"
	"path/filepath"
	"regexp"

	"test_package/pkg/models"
	"test_package/pkg/packer"
	"test_package/pkg/ssh"
	"test_package/pkg/version"
)

// Repository управляет пакетами на удаленном сервере
type Repository struct {
	sshClient *ssh.Client
	remoteDir string
	localDir  string
}

// New создает новый экземпляр репозитория
func New(sshClient *ssh.Client, remoteDir, localDir string) *Repository {
	return &Repository{
		sshClient: sshClient,
		remoteDir: remoteDir,
		localDir:  localDir,
	}
}

// FindPackage находит пакет с указанным именем и версией на сервере
func (r *Repository) FindPackage(name, versionConstraint string) (string, error) {
	// Получаем список файлов на сервере
	files, err := r.sshClient.ListFiles(r.remoteDir)
	if err != nil {
		return "", fmt.Errorf("failed to list files: %w", err)
	}

	var candidates []packageInfo

	// Ищем все файлы с нужным именем
	pattern := regexp.MustCompile(fmt.Sprintf(`^%s-([\d.]+)\.tar\.gz$`, regexp.QuoteMeta(name)))

	for _, file := range files {
		fileName := filepath.Base(file)
		matches := pattern.FindStringSubmatch(fileName)
		if len(matches) == 2 {
			pkgVersion := matches[1]

			// Если указано ограничение версии, проверяем его
			if versionConstraint != "" {
				matches, err := version.CompareVersions(pkgVersion, versionConstraint)
				if err != nil {
					continue
				}
				if !matches {
					continue
				}
			}

			candidates = append(candidates, packageInfo{
				path:    file,
				version: pkgVersion,
			})
		}
	}

	if len(candidates) == 0 {
		return "", fmt.Errorf("package %s not found", name)
	}

	// Выбираем самую новую версию
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		comp, err := compareVersions(candidate.version, best.version)
		if err == nil && comp > 0 {
			best = candidate
		}
	}

	return best.path, nil
}

// packageInfo представляет информацию о пакете
type packageInfo struct {
	path    string
	version string
}

// GetInstalledVersion возвращает версию установленного пакета
func (r *Repository) GetInstalledVersion(packageName string) (string, error) {
	packageDir := filepath.Join(r.localDir, packageName)
	metadata, err := packer.ReadPackageMetadata(packageDir)
	if err != nil {
		return "", err
	}

	return metadata.Version, nil
}

// GetPackageDependencies возвращает зависимости пакета
func (r *Repository) GetPackageDependencies(packageName string) ([]models.Dependency, error) {
	packageDir := filepath.Join(r.localDir, packageName)
	metadata, err := packer.ReadPackageMetadata(packageDir)
	if err != nil {
		return nil, err
	}

	return metadata.Packets, nil
}

// compareVersions сравнивает две версии
func compareVersions(v1, v2 string) (int, error) {
	return version.CompareVersionStrings(v1, v2)
}
