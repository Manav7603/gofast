package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/manavpandya/Goboilerplate/internal/cli"
	"github.com/manavpandya/Goboilerplate/internal/config"
)

func main() {
	name := flag.String("name", "", "Project name (non-interactive)")
	backend := flag.String("backend", "gin", "Backend: gin, fiber, echo (non-interactive)")
	database := flag.String("database", "", "Database: none, postgres, mysql, mongodb (non-interactive)")
	auth := flag.String("auth", "", "Auth: none, google (non-interactive)")
	refreshToken := flag.Bool("refresh-token", false, "Use refresh token for longer sessions (only when auth=google)")
	crud := flag.Bool("crud", true, "Include basic CRUD (non-interactive)")
	frontend := flag.Bool("frontend", true, "Include basic React frontend (non-interactive)")
	flag.Parse()

	var cfg *config.Config
	if *name != "" {
		cfg = &config.Config{
			ProjectName:      config.SanitizeProjectName(*name),
			ModulePath:       "example.com/" + config.SanitizeProjectName(*name),
			Backend:          strings.ToLower(*backend),
			Database:         strings.ToLower(*database),
			Auth:             strings.ToLower(*auth),
			UseRefreshToken:  *refreshToken,
			IncludeCRUD:      *crud,
			IncludeFrontend:  *frontend,
		}
		if !config.IsValidBackend(cfg.Backend) {
			fmt.Fprintf(os.Stderr, "Error: invalid backend %q (use gin, fiber, echo)\n", *backend)
			os.Exit(1)
		}
		if !config.IsValidDatabase(cfg.Database) {
			fmt.Fprintf(os.Stderr, "Error: invalid database %q (use none, postgres, mysql, mongodb)\n", *database)
			os.Exit(1)
		}
		if !config.IsValidAuth(cfg.Auth) {
			fmt.Fprintf(os.Stderr, "Error: invalid auth %q (use none, google)\n", *auth)
			os.Exit(1)
		}
	}

	var templates fs.FS = templatesFS
	if d, err := os.Stat("templates"); err == nil && d.IsDir() {
		templates = os.DirFS(".")
	}
	if err := cli.Run(templates, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
