package crud

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/console"
)

//go:embed frontend/*.ts frontend/*.tsx
var frontend embed.FS

type installCommand struct{}

func (*installCommand) Name() string        { return "crud:install" }
func (*installCommand) Description() string { return "Install the CRUD React components" }

func (*installCommand) Run(ctx context.Context, c *console.Console) error {
	root, err := os.OpenRoot(config.From(ctx).App.BasePath)
	if err != nil {
		return fmt.Errorf("open application directory: %w", err)
	}
	defer root.Close()

	dir := filepath.Join("resources", "js", "components", "crud")
	if err := root.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create CRUD components directory: %w", err)
	}

	files, err := frontend.ReadDir("frontend")
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := frontend.ReadFile("frontend/" + file.Name())
		if err != nil {
			return err
		}

		target := filepath.Join(dir, file.Name())
		display := filepath.ToSlash(target)
		err = installFile(root, target, data)
		if errors.Is(err, fs.ErrExist) {
			c.Warnf("Skipped %s (already exists).", display)
			continue
		}
		if err != nil {
			return fmt.Errorf("install %s: %w", display, err)
		}
		c.Successf("Installed %s.", display)
	}
	return nil
}

func installFile(root *os.Root, target string, data []byte) error {
	file, err := root.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return errors.Join(err, root.Remove(target))
	}
	return nil
}
