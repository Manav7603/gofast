package cli

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/manavpandya/Goboilerplate/internal/config"
	"github.com/manavpandya/Goboilerplate/internal/generator"
	"github.com/manavpandya/Goboilerplate/internal/prompts"
)

// Run runs the CLI: if cfg is nil, prompts interactively; then validate and generate.
// templatesRoot is the embedded fs.FS root containing base, backend/*/template, frontend/*/template.
func Run(templatesRoot fs.FS, cfg *config.Config) error {
	fmt.Print("\n🚀 Go Boilerplate – backend-focused generator\n\n")

	if cfg == nil {
		answers, err := prompts.Ask()
		if err != nil {
			return err
		}
		cfg = &config.Config{
			ProjectName:      config.SanitizeProjectName(answers.ProjectName),
			ModulePath:       "example.com/" + config.SanitizeProjectName(answers.ProjectName),
			Backend:          prompts.BackendToConfig[answers.BackendChoice],
			Database:         prompts.DatabaseToConfig[answers.DatabaseChoice],
			Auth:             prompts.AuthToConfig[answers.AuthChoice],
			UseRefreshToken:  answers.UseRefreshToken,
			IncludeCRUD:      answers.IncludeCRUD,
			IncludeFrontend:  answers.IncludeFrontend,
		}
		// Collect env values in terminal so we can write backend/.env (no errors on run)
		fmt.Println()
		envVars, err := prompts.AskEnv(cfg)
		if err != nil {
			return err
		}
		cfg.Env = envVars
	}

	if !config.IsValidBackend(cfg.Backend) {
		return fmt.Errorf("invalid backend: %s", cfg.Backend)
	}
	if !config.IsValidDatabase(cfg.Database) {
		return fmt.Errorf("invalid database: %s", cfg.Database)
	}
	if !config.IsValidAuth(cfg.Auth) {
		return fmt.Errorf("invalid auth: %s", cfg.Auth)
	}

	targetDir := filepath.Join(".", cfg.ProjectName)
	if err := generator.Generate(cfg, targetDir, templatesRoot); err != nil {
		return err
	}

	fmt.Print("\n✅ Project created successfully!\n\n")
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)
	fmt.Println("  cd backend && go mod tidy && go run .")
	if cfg.IncludeFrontend {
		fmt.Println("  cd frontend && npm install && npm run dev")
	}
	fmt.Println()
	return nil
}
