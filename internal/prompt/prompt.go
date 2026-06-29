package prompt

import (
	"errors"
	"strings"

	"github.com/charmbracelet/huh"
)

type ProjectType string

const (
	ProjectTypeSupabase ProjectType = "supabase"
	ProjectTypeGoOnly   ProjectType = "go_only"
)

type DBLibrary string

const (
	DBLibraryGorm DBLibrary = "gorm"
	DBLibrarySqlx DBLibrary = "sqlx"
)

type Options struct {
	ModulePath  string
	ProjectType ProjectType
	DBLibrary   DBLibrary
	RLS         bool
}

func Run() (Options, error) {
	var opts Options
	var projectType string
	var dbLibrary string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project module path").
				Placeholder("github.com/acme/my-api").
				Value(&opts.ModulePath).
				Validate(func(s string) error {
					parts := strings.Split(s, "/")
					if len(parts) < 2 {
						return errors.New("module path must have at least two segments (e.g. github.com/acme/my-api)")
					}
					if strings.ContainsAny(s, " \t") {
						return errors.New("module path must not contain spaces")
					}
					return nil
				}),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Project type").
				Options(
					huh.NewOption("Go + Supabase", "supabase"),
					huh.NewOption("Go only", "go_only"),
				).
				Value(&projectType),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Database library").
				Options(
					huh.NewOption("GORM", "gorm"),
					huh.NewOption("sqlx", "sqlx"),
				).
				Value(&dbLibrary),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Enable Row-Level Security (RLS)?").
				Value(&opts.RLS),
		).WithHideFunc(func() bool {
			return projectType != "supabase"
		}),
	)

	if err := form.Run(); err != nil {
		return Options{}, err
	}

	opts.ProjectType = ProjectType(projectType)
	opts.DBLibrary = DBLibrary(dbLibrary)

	return opts, nil
}
