package runner

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gshk99/beholder/internal/prepare"
	"gshk99/beholder/internal/spec"
	"gshk99/beholder/internal/types"

	"go.yaml.in/yaml/v3"
)

func ExecuteTasks(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", path, err)
	}

	var config types.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	if (len(config.InitialTasks) == 0 ||
		len(config.PrepareTasks) == 0 ||
		len(config.FinalTasks) == 0) &&
		config.Specfile == "" {
		fmt.Println("Nothing to do")
		return nil
	}

	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dir)

	if config.Workdir == "" {
		tempDir, err := os.MkdirTemp("/tmp", "beholder-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tempDir)

		config.Workdir = tempDir
	} else {
		info, err := os.Stat(config.Workdir)
		if err != nil {
			return err
		}

		if !info.IsDir() {
			return fmt.Errorf("%s is not dir", config.Workdir)
		}
	}

	err = prepare.InstallDependencies(ctx, config.Dependencies)
	if err != nil {
		return err
	}

	specFile := filepath.Join(config.Workdir, config.Specfile)
	_, err = spec.GetSpecfile(specFile)
	if err != nil {
		return err
	}

	return nil
}
