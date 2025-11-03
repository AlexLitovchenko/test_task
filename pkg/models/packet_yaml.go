package models

import "gopkg.in/yaml.v3"

// UnmarshalYAML обрабатывает специальный случай, когда target может быть строкой или объектом для YAML
func (t *Target) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		// Это строка
		t.Path = value.Value
		return nil
	}

	// Это объект
	type targetYAML struct {
		Path    string   `yaml:"path"`
		Exclude []string `yaml:"exclude"`
	}

	var tmp targetYAML
	if err := value.Decode(&tmp); err != nil {
		return err
	}

	t.Path = tmp.Path
	t.Exclude = tmp.Exclude
	return nil
}
