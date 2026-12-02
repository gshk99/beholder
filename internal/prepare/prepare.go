package prepare

import (
	"context"
	"fmt"

	"gshk99/beholder/internal/types"

	"github.com/gogrlx/snack"
	"github.com/gogrlx/snack/detect"
)

func InstallDependencies(ctx context.Context, deps []types.Package) error {
	if len(deps) == 0 {
		return nil
	}

	fmt.Println("Installing dependencies...")

	pkgs := make([]snack.Target, 0, len(deps))
	for _, dep := range deps {
		if dep.Name == "" {
			continue
		}

		pkgs = append(pkgs, snack.Target(dep))
	}

	err := installDependenciesSystem(ctx, &pkgs)
	if err != nil {
		return err
	}

	return nil
}

func installDependenciesSystem(ctx context.Context, pkgs *[]snack.Target) error {
	mgr, err := detect.Default()
	if err != nil {
		return err
	}
	fmt.Println("Detected:", mgr.Name())

	result, err := mgr.Install(ctx, *pkgs)
	if err != nil {
		return err
	}

	fmt.Printf("Installed: %d; Updated: %d; Unchanged: %d\n", len(result.Installed), len(result.Updated), len(result.Unchanged))

	return nil
}
