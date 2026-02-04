package generator

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"goboilerplate/internal/config"
	"goboilerplate/internal/copier"
	"goboilerplate/internal/replacer"
)

const templatePrefix = "templates/"

// Generate creates the project at targetDir using cfg and templates from templatesRoot.
func Generate(cfg *config.Config, targetDir string, templatesRoot fs.FS) error {
	abs, _ := filepath.Abs(targetDir)
	if _, err := os.Stat(abs); err == nil {
		return fmt.Errorf("directory already exists: %s", abs)
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	context := buildContext(cfg, templatesRoot)

	// 1) Base
	if err := copier.CopyFSFromRoot(templatesRoot, templatePrefix+"base", targetDir); err != nil {
		return err
	}

	// 2) Backend
	backendDest := filepath.Join(targetDir, "backend")
	if err := copier.CopyFSFromRoot(templatesRoot, templatePrefix+"backend/"+cfg.Backend+"/template", backendDest); err != nil {
		return err
	}

	// 3) Database (optional)
	if cfg.HasDatabase() {
		dbPath := templatePrefix + "db/" + cfg.Database + "/template"
		if err := copier.CopyFSFromRoot(templatesRoot, dbPath, backendDest); err != nil {
			return err
		}
	}

	// 4) Auth (optional)
	if cfg.HasAuth() {
		authPath := templatePrefix + "auth/" + cfg.Auth + "/template"
		if err := copier.CopyFSFromRoot(templatesRoot, authPath, backendDest); err != nil {
			return err
		}
	}

	// 5) CRUD (optional)
	if cfg.IncludeCRUD {
		crudPath := templatePrefix + "crud/basic/template"
		if err := copier.CopyFSFromRoot(templatesRoot, crudPath, backendDest); err != nil {
			return err
		}
		// Keep only handlers for selected backend; remove others
		for _, b := range []string{"gin", "fiber", "echo"} {
			if b != cfg.Backend {
				_ = os.Remove(filepath.Join(backendDest, "handlers_"+b+".go"))
			}
		}
	}

	// 6) Frontend (optional)
	if cfg.IncludeFrontend {
		frontendPath := templatePrefix + "frontend/react-basic/template"
		frontendDest := filepath.Join(targetDir, "frontend")
		if err := copier.CopyFSFromRoot(templatesRoot, frontendPath, frontendDest); err != nil {
			return err
		}
	}

	// 7) Replace placeholders
	if err := replacer.Replace(targetDir, context); err != nil {
		return err
	}

	// 8) Write backend .env.example (env template)
	envContent := buildEnvExampleContent(cfg)
	if envContent != "" {
		envPath := filepath.Join(backendDest, ".env.example")
		if err := os.WriteFile(envPath, []byte(envContent), 0644); err != nil {
			return err
		}
	}

	return nil
}

func buildContext(cfg *config.Config, templatesRoot fs.FS) map[string]string {
	ctx := map[string]string{
		"__PROJECT_NAME__":     cfg.ProjectName,
		"__MODULE_PATH__":      cfg.ModulePath,
		"__BACKEND__":          cfg.Backend,
		"__BACKEND_PORT__":     "8080",
		"__FRONTEND_PORT__":    "5173",
		"__EXTRA_IMPORTS__":    "",
		"__DB_INIT__":          "",
		"__STORE_INIT__":      "",
		"__AUTH_MIDDLEWARE__":  "",
		"__AUTH_ROUTES__":     "",
		"__CRUD_ROUTES__":     "",
	}
	if cfg.HasDatabase() {
		ctx["__EXTRA_IMPORTS__"] = "\t\"log\"\n"
	}

	// Database init snippet
	if cfg.HasDatabase() {
		ctx["__DB_INIT__"] = readSnippet(templatesRoot, templatePrefix+"db/"+cfg.Database+"/init_snippet.txt")
	}

	// Store init: memory when CRUD without DB, or DB-backed store when CRUD + DB
	if cfg.IncludeCRUD {
		if cfg.HasDatabase() {
			ctx["__STORE_INIT__"] = readSnippet(templatesRoot, templatePrefix+"db/"+cfg.Database+"/store_init_snippet.txt")
		} else {
			ctx["__STORE_INIT__"] = readSnippet(templatesRoot, templatePrefix+"crud/basic/store_init_memory.txt")
		}
	}

	// Auth snippets (per backend)
	if cfg.HasAuth() {
		ctx["__AUTH_MIDDLEWARE__"] = readSnippet(templatesRoot, templatePrefix+"auth/google/middleware_"+cfg.Backend+".txt")
		ctx["__AUTH_ROUTES__"] = readSnippet(templatesRoot, templatePrefix+"auth/google/routes_"+cfg.Backend+".txt")
	}

	// CRUD routes (per backend)
	if cfg.IncludeCRUD {
		ctx["__CRUD_ROUTES__"] = readSnippet(templatesRoot, templatePrefix+"crud/basic/routes_"+cfg.Backend+".txt")
	}

	// README / HOW_TO_USE content
	ctx["__DATABASE_LABEL__"] = databaseLabel(cfg.Database)
	ctx["__DATABASE_NOTE__"] = databaseNote(cfg.Database)
	ctx["__AUTH_LABEL__"] = authLabel(cfg.Auth)
	ctx["__FEATURES_LIST__"] = buildFeaturesList(cfg)
	ctx["__SETUP_INSTRUCTIONS__"] = buildSetupInstructions(cfg)
	ctx["__ENV_VARS__"] = buildEnvVars(cfg)
	ctx["__API_ENDPOINTS__"] = buildAPIEndpoints(cfg)
	ctx["__HOW_TO_USE__"] = buildHowToUse(cfg)

	return ctx
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func readSnippet(root fs.FS, path string) string {
	data, err := fs.ReadFile(root, path)
	if err != nil {
		return ""
	}
	return string(data)
}

func databaseLabel(d string) string {
	switch d {
	case config.DBPostgres:
		return "PostgreSQL"
	case config.DBMySQL:
		return "MySQL"
	case config.DBMongoDB:
		return "MongoDB"
	default:
		return "None"
	}
}

func authLabel(a string) string {
	if a == config.AuthGoogle {
		return "Google OAuth"
	}
	return "None"
}

func databaseNote(d string) string {
	if d == "" {
		return "Not included."
	}
	return "Configure via `DATABASE_URL` in `db.go`. Run your database locally or with Docker, then set the connection string."
}

func buildFeaturesList(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("- **Backend:** " + capitalize(cfg.Backend) + "\n")
	b.WriteString("- **Database:** " + databaseLabel(cfg.Database) + "\n")
	b.WriteString("- **Auth:** " + authLabel(cfg.Auth) + "\n")
	if cfg.IncludeCRUD {
		b.WriteString("- **CRUD:** Basic items API\n")
	}
	if cfg.IncludeFrontend {
		b.WriteString("- **Frontend:** React (Vite)\n")
	}
	return b.String()
}

func buildSetupInstructions(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("1. **Backend**\n   ```bash\n   cd backend\n   go mod tidy\n   go run .\n   ```\n   Server: `http://localhost:8080`\n\n")
	if cfg.HasDatabase() {
		b.WriteString("2. **Database**\n   Set `DATABASE_URL` (see Environment variables below). Start PostgreSQL/MySQL/MongoDB locally or with Docker.\n\n")
	}
	if cfg.HasAuth() {
		b.WriteString("3. **Auth (Google)**\n   Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in `.env`. Configure redirect URI in Google Cloud Console.\n\n")
	}
	if cfg.IncludeFrontend {
		b.WriteString("4. **Frontend**\n   ```bash\n   cd frontend\n   npm install\n   npm run dev\n   ```\n   App: `http://localhost:5173`\n")
	}
	return b.String()
}

func buildEnvVars(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("- `PORT` – server port (default: 8080)\n")
	if cfg.HasDatabase() {
		b.WriteString("- `DATABASE_URL` – connection string for " + databaseLabel(cfg.Database) + "\n")
	}
	if cfg.HasAuth() {
		b.WriteString("- `GOOGLE_CLIENT_ID` – Google OAuth client ID\n")
		b.WriteString("- `GOOGLE_CLIENT_SECRET` – Google OAuth client secret\n")
	}
	return b.String()
}

func buildAPIEndpoints(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("- `GET /health` – health check\n")
	b.WriteString("- `GET /api` – example message\n")
	if cfg.IncludeCRUD {
		b.WriteString("- `GET /api/items` – list items\n")
		b.WriteString("- `GET /api/items/:id` – get item\n")
		b.WriteString("- `POST /api/items` – create item (JSON: `{\"id\":\"1\",\"title\":\"Item 1\"}`)\n")
		b.WriteString("- `PUT /api/items/:id` – update item\n")
		b.WriteString("- `DELETE /api/items/:id` – delete item\n")
	}
	if cfg.HasAuth() {
		b.WriteString("- `GET /auth/google` – start Google login\n")
		b.WriteString("- `GET /auth/google/callback` – OAuth callback (implement in auth.go)\n")
	}
	return b.String()
}

func buildHowToUse(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("## Quick start\n\n")
	b.WriteString("```bash\ncd backend && go mod tidy && go run .\n```\n\n")
	b.WriteString("## API examples\n\n")
	b.WriteString("- Health: `curl http://localhost:8080/health`\n")
	b.WriteString("- API: `curl http://localhost:8080/api`\n")
	if cfg.IncludeCRUD {
		b.WriteString("- Create item: `curl -X POST http://localhost:8080/api/items -H 'Content-Type: application/json' -d '{\"id\":\"1\",\"title\":\"First\"}'`\n")
		b.WriteString("- List items: `curl http://localhost:8080/api/items`\n")
	}
	if cfg.IncludeFrontend {
		b.WriteString("\n## Frontend\n\n```bash\ncd frontend && npm install && npm run dev\n```\n")
	}
	return b.String()
}

// buildEnvExampleContent returns the content for backend/.env.example.
func buildEnvExampleContent(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("# Copy to .env and set values.\n")
	b.WriteString("# Server\n")
	b.WriteString("PORT=8080\n\n")
	if cfg.HasDatabase() {
		b.WriteString("# Database - " + databaseLabel(cfg.Database) + "\n")
		switch cfg.Database {
		case config.DBPostgres:
			b.WriteString("DATABASE_URL=postgres://user:password@localhost:5432/" + cfg.ProjectName + "?sslmode=disable\n\n")
		case config.DBMySQL:
			b.WriteString("DATABASE_URL=user:password@tcp(localhost:3306)/" + cfg.ProjectName + "\n\n")
		case config.DBMongoDB:
			b.WriteString("DATABASE_URL=mongodb://localhost:27017\n\n")
		default:
			b.WriteString("DATABASE_URL=\n\n")
		}
	}
	if cfg.HasAuth() {
		b.WriteString("# Google OAuth\n")
		b.WriteString("GOOGLE_CLIENT_ID=\n")
		b.WriteString("GOOGLE_CLIENT_SECRET=\n")
	}
	return b.String()
}
