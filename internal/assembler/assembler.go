package assembler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jurck222/go-scaffolder/internal/prompt"
)

func Assemble(templateDir, outputDir string, opts prompt.Options) error {
	baseDir := filepath.Join(templateDir, "base", "app")
	if err := copyDir(baseDir, outputDir); err != nil {
		return fmt.Errorf("copying base: %w", err)
	}

	dbDir := filepath.Join(templateDir, "db", string(opts.DBLibrary), "app")
	if err := copyDir(dbDir, outputDir); err != nil {
		return fmt.Errorf("copying db overlay: %w", err)
	}

	if opts.RLS {
		rlsDir := filepath.Join(templateDir, "features", "rls", "app")
		if err := copyDir(rlsDir, outputDir); err != nil {
			return fmt.Errorf("copying rls overlay: %w", err)
		}

		rlsDBDir := filepath.Join(templateDir, "features", fmt.Sprintf("rls-%s", opts.DBLibrary), "app")
		if err := copyDir(rlsDBDir, outputDir); err != nil {
			return fmt.Errorf("copying rls-db overlay: %w", err)
		}
	}

	if opts.ProjectType == prompt.ProjectTypeSupabase {
		if err := os.Rename(
			filepath.Join(outputDir, ".env.supabase.example"),
			filepath.Join(outputDir, ".env.example"),
		); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("renaming supabase env: %w", err)
		}
	} else {
		os.Remove(filepath.Join(outputDir, ".env.supabase.example"))
	}

	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(dst, relPath)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		return os.WriteFile(targetPath, data, info.Mode())
	})
}
