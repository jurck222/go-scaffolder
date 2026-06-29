package scaffold

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jurck222/go-scaffolder/internal/assembler"
	"github.com/jurck222/go-scaffolder/internal/config"
	"github.com/jurck222/go-scaffolder/internal/prompt"
	"github.com/jurck222/go-scaffolder/internal/replacer"
	"github.com/jurck222/go-scaffolder/internal/runner"
)

func Run(cfg config.Config, opts prompt.Options, r runner.Runner) error {
	outputDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "go-scaffold-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	templateDir := filepath.Join(tmpDir, "template")
	fmt.Println("Cloning template repository...")
	if err := r.GitClone(cfg.TemplateURL, templateDir); err != nil {
		return fmt.Errorf("failed to clone template repo: %w\n\nMake sure you have access to %s.\nIf using SSH, check that your key is added. If using HTTPS, check your credentials.", err, cfg.TemplateURL)
	}

	desc := describeProject(opts)
	fmt.Printf("Assembling project: %s...\n", desc)
	if err := assembler.Assemble(templateDir, outputDir, opts); err != nil {
		return fmt.Errorf("assembling project: %w", err)
	}

	fmt.Println("Replacing module path...")
	if err := replacer.ReplaceModulePath(outputDir, opts.ModulePath); err != nil {
		return fmt.Errorf("replacing module path: %w", err)
	}

	fmt.Println("Running go mod tidy...")
	if err := r.GoModTidy(outputDir); err != nil {
		return fmt.Errorf("go mod tidy failed: %w", err)
	}

	if opts.ProjectType == prompt.ProjectTypeSupabase {
		if !r.CommandExists("supabase") {
			fmt.Println("\nsupabase CLI not found; skipping supabase init.")
			fmt.Println("Install it from https://supabase.com/docs/guides/cli")
		} else {
			fmt.Println("Initializing Supabase...")
			if err := r.SupabaseInit(outputDir); err != nil {
				return fmt.Errorf("supabase init failed: %w", err)
			}
		}
	}

	fmt.Println("\n✓ Project scaffolded in current directory")
	fmt.Println("\nNext steps:")
	fmt.Println("  cp .env.example .env")
	fmt.Println("  # Edit .env with your database credentials")
	fmt.Println("  go run ./cmd/server")

	return nil
}

func describeProject(opts prompt.Options) string {
	var parts []string
	if opts.ProjectType == prompt.ProjectTypeSupabase {
		parts = append(parts, "Go + Supabase")
	} else {
		parts = append(parts, "Go only")
	}
	parts = append(parts, "with "+string(opts.DBLibrary))
	if opts.RLS {
		parts = append(parts, "and RLS")
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += " " + parts[i]
	}
	return result
}
