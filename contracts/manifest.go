package contracts

type Manifest struct {
	Name     string         `yaml:"name"`
	Version  string         `yaml:"version"`
	Language string         `yaml:"language"`
	Entry    string         `yaml:"entry"`
	Provides []string       `yaml:"provides"`
	Requires []string       `yaml:"requires"`
	Config   map[string]any `yaml:"config"`
}
