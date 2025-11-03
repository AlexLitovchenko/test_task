package models

// PacketMetadata представляет метаданные пакета
type PacketMetadata struct {
	Name    string       `json:"name"`
	Version string       `json:"version"`
	Packets []Dependency `json:"packets,omitempty"`
}
