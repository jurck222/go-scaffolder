package replacer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const TemplateModulePath = "github.com/Calda-Development/template"

func ReplaceModulePath(dir, newModulePath string) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		name := d.Name()
		if !strings.HasSuffix(name, ".go") && name != "go.mod" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}

		content := string(data)
		replaced := strings.ReplaceAll(content, TemplateModulePath, newModulePath)
		if replaced == content {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		return os.WriteFile(path, []byte(replaced), info.Mode())
	})
}
