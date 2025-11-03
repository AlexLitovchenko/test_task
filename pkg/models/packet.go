package models

import "encoding/json"

// PacketConfig представляет конфигурацию пакета для упаковки
type PacketConfig struct {
	Name    string       `json:"name" yaml:"name"`
	Version string       `json:"ver" yaml:"ver"`
	Targets []Target     `json:"targets" yaml:"targets"`
	Packets []Dependency `json:"packets,omitempty" yaml:"packets,omitempty"`
}

// Target представляет путь к файлам с опциональным исключением
type Target struct {
	Path    string   `json:"path,omitempty" yaml:"path,omitempty"`
	Exclude []string `json:"exclude,omitempty" yaml:"exclude,omitempty"`
}

// UnmarshalJSON обрабатывает специальный случай, когда target может быть строкой или объектом
func (t *Target) UnmarshalJSON(data []byte) error {
	// Пытаемся сначала как строку
	var pathStr string
	if err := json.Unmarshal(data, &pathStr); err == nil {
		t.Path = pathStr
		return nil
	}

	// Иначе как объект
	type alias Target
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*t = Target(a)
	return nil
}
