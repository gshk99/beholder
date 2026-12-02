package types

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	VCS          *VCSConfig        `yaml:"vcs,omitempty"`
	Specfile     string            `yaml:"specfile,omitempty"`
	Env          map[string]string `yaml:"env,omitempty"`
	Workdir      string            `yaml:"workdir,omitempty"`
	Dependencies []Package         `yaml:"dependencies,omitempty"`
	InitialTasks []Task            `yaml:"initial"`
	PrepareTasks []Task            `yaml:"prepare"`
	FinalTasks   []Task            `yaml:"final"`
}

type VCSConfig struct {
	URL        string `yaml:"url"`
	TagPattern string `yaml:"tag_pattern,omitempty"`
}

type Package struct {
	Name string `yaml:"name"`
	// Version pins a specific version. If empty, the latest is used.
	// Comparison operators are supported where the backend allows them
	// (e.g. ">=1.2.3", "<2.0", "1.2.3-4").
	Version string `yaml:"version,omitempty"`
	// FromRepo constrains the install to a specific repository
	// (e.g. "unstable", "community", "epel").
	FromRepo string `yaml:"repo,omitempty"`
	// Source is a local file path or URL for package files
	// (e.g. .deb, .rpm, .pkg.tar.zst). When set, Name is used only
	// for display/logging.
	Source string `yaml:"source,omitempty"`
}

type Task struct {
	Name string            `yaml:"name"`
	Cmd  CommandList       `yaml:"cmd"`
	Dir  string            `yaml:"dir,omitempty"`
	Env  map[string]string `yaml:"env,omitempty"`
}

type CommandList []string

func (c *CommandList) UnmarshalYAML(value *yaml.Node) error {
	var single string
	if err := value.Decode(&single); err == nil {
		*c = []string{single}
		return nil
	}

	var multi []string
	if err := value.Decode(&multi); err == nil {
		*c = multi
		return nil
	}

	return fmt.Errorf("the 'cmd' field must be a string or a list of strings")
}
