package models

// PackagesConfig представляет конфигурацию для распаковки
type PackagesConfig struct {
	Packages []PackageSpec `json:"packages" yaml:"packages"`
}

// PackageSpec представляет спецификацию пакета с опциональной версией
type PackageSpec struct {
	Name    string `json:"name" yaml:"name"`
	Version string `json:"ver,omitempty" yaml:"ver,omitempty"`
}

// Dependency представляет зависимость пакета
type Dependency struct {
	Name    string `json:"name" yaml:"name"`
	Version string `json:"ver" yaml:"ver"`
}
