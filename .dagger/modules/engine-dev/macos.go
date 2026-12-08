package main

import (
	"context"
	"fmt"
)

// macosPackages are the packages that must compile for macOS: the ones that
// an engine needs when it runs outside the engine container.
var macosPackages = []string{"./core/schema", "./engine/server"}

// The packages that an engine needs outside the engine container compile for
// macOS (arm64). Code in them, or in a package that they import, that
// compiles for Linux only goes in a _linux.go file, with a stub for other
// systems. Test files are not compiled.
// +check
func (dev *EngineDev) MacosBuild(ctx context.Context) error {
	_, err := dev.GoEnv(nil, false).
		WithEnvVariable("GOOS", "darwin").
		WithEnvVariable("GOARCH", "arm64").
		WithExec(append([]string{"go", "build"}, macosPackages...)).
		Sync(ctx)
	if err != nil {
		return fmt.Errorf("%v must compile for darwin/arm64 (put Linux-only code in a _linux.go file, with a stub for other systems): %w",
			macosPackages, err)
	}
	return nil
}
