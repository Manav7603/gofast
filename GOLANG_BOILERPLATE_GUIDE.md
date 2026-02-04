# Building a Boilerplate Generator in Go (Like the JS Reference)

This guide explains how the **ForReference** JavaScript CLI works and how to build the same (and more) in **Go**.

---

## What the Reference Does

The reference is a **CLI boilerplate generator** with:

| Component | Role |
|-----------|------|
| **CLI** | Entry point: welcome, run prompts, validate, call generator, print next steps |
| **Prompts** | Interactive questions: project name, language (JS/TS), frontend, auth, backend, database |
| **Generator** | Decide which templates to use → copy them → replace placeholders → post-process (auth wiring, merge package.json, move migrations) |
| **Copier** | Recursive copy; merge `package.json` on conflict |
| **Replacer** | Walk tree, replace `__PLACEHOLDER__` in text files (skip binaries) |
| **Templates** | Composable dirs: `templates/{category}/{variant}/{lang}/template/` (e.g. `frontend/react-vite/ts/template/`) |

Flow: **Prompts → Validate → Copy templates → Replace placeholders → Post-process → Done.**

---

## Go Equivalent: Same Features, Better Tooling

You can mirror this in Go and add more functionality by using standard library + a few libraries.

### 1. Project Layout (Go)

```
goboilerplate/
├── main.go                 # Entry: parse flags, run CLI
├── go.mod
├── internal/
│   ├── cli/
│   │   └── cli.go         # Welcome, run prompts, validate, call generator
│   ├── prompts/
│   │   └── prompts.go    # Interactive questions (survey/bubbletea)
│   ├── generator/
│   │   └── generator.go  # Orchestrate copy + replace + post-process
│   ├── copier/
│   │   └── copier.go     # Recursive copy, merge go.mod / package.json
│   ├── replacer/
│   │   └── replacer.go   # Walk dir, replace __KEY__ in text files
│   └── config/
│       └── config.go     # Answers / config struct
├── templates/             # Same idea as reference
│   ├── base/
│   ├── frontend/
│   ├── backend/
│   ├── auth/
│   └── db/
└── README.md
```

### 2. Libraries to Use

| Need | Go option |
|------|-----------|
| Interactive prompts | [survey](https://github.com/AlecAivazis/survey) or [bubbletea](https://github.com/charmbracelet/bubbletea) |
| Colored output | [chalk equivalent](https://github.com/fatih/color) or [lipgloss](https://github.com/charmbracelet/lipgloss) |
| File copy / ensure dir | `os`, `path/filepath`, `io`, or [copy](https://pkg.go.dev/github.com/otiai10/copy) |
| Recursive walk | `filepath.WalkDir` |
| Placeholder replace | `strings.ReplaceAll` or `text/template` for advanced cases |
| JSON merge (go.mod, package.json) | `encoding/json` + merge logic |

### 3. Mapping Reference → Go

- **cli.js** → `internal/cli/cli.go`: same flow (welcome → prompts → validate → generate → “Next steps”).
- **prompts.js** → `internal/prompts/prompts.go`: same questions; store answers in a `Config` struct (project name, frontend, backend, auth, db, etc.).
- **generator.js** → `internal/generator/generator.go`:
  - `getTemplatesToCopy(answers)` → return list of `{path, dest}`.
  - Create target dir, run copier for each, build context map, run replacer, then post-process (auth wiring, DB-specific files, migrations).
- **copier.js** → `internal/copier/copier.go`: recursive copy; on conflict, merge `go.mod` / `package.json` (deps, module path) instead of overwriting.
- **replacer.js** → `internal/replacer/replacer.go`: `filepath.WalkDir`; for each text file, replace `__PROJECT_NAME__`, `__BACKEND__`, etc., skip binary by extension.
- **utils.js** → `internal/config` or a small `pkg/sanitize`: e.g. `SanitizeProjectName(name string) string`.

### 4. Templates in Go

Keep the same **composable** idea:

- **base**: `.gitignore`, `README.md`, optional `docker-compose` stub.
- **backend**: e.g. `backend/gin`, `backend/echo`, `backend/chi`, `backend/fiber` (each with `template/`).
- **frontend**: same as reference (React/Vite, Next, etc.) — the generator just copies frontend templates; no need to be Go-specific unless you add Go-based tooling.
- **auth**: e.g. `auth/jwt`, `auth/oauth-google`, `auth/oauth-github`, `auth/email-password` (templates that drop into backend).
- **db**: `db/postgres`, `db/mysql`, `db/mongodb` (Docker Compose + migrations or driver snippets).

Use a **context map** for replacement, e.g.:

```go
context := map[string]string{
    "__PROJECT_NAME__":  cfg.ProjectName,
    "__BACKEND__":       cfg.Backend,
    "__FRONTEND__":      cfg.Frontend,
    "__AUTH_TYPE__":     cfg.AuthType,
    "__DB_PROVIDER__":   cfg.Database,
    "__BACKEND_PORT__":  "8080",
    "__HAS_AUTH__":      strconv.FormatBool(cfg.IncludeAuth),
    // ...
}
```

---

## How to Add *More* Functionality in Go

1. **Single binary, no Node**  
   Distribute one `goboilerplate` (or `create-go-app`) binary; no `npx` or Node required.

2. **Non-interactive mode**  
   Flags: `--name`, `--backend=gin`, `--db=postgres`, `--auth=jwt`, `--yes`. Use answers from flags when provided, otherwise prompt. Enables CI/scripts.

3. **Go-native backends**  
   Add templates for **Gin**, **Echo**, **Chi**, **Fiber**, **net/http** with:
   - Server skeleton, health route, optional auth middleware
   - `go.mod` with correct module path and dependencies

4. **Smarter merging**  
   - **go.mod**: merge `require` blocks when combining backend + auth + db templates.
   - **Config files**: merge YAML/TOML (e.g. app config, Docker Compose) instead of overwriting.

5. **Validation and dependencies**  
   - Validate combinations (e.g. “auth requires backend”) like the reference.
   - Optional: check `docker`, `go`, `node` in PATH and suggest install if missing.

6. **Plugins or recipe files**  
   - “Recipes” (e.g. `recipe.yaml`) that list template names + options so one command can generate a full stack (e.g. `goboilerplate --recipe=fullstack-api`).

7. **Post-process in Go**  
   - Inject auth middleware into `main.go` or `router.go` by parsing and inserting code (AST or string markers).
   - Move migration files, rename files (e.g. auth-mongodb → auth when DB is MongoDB), like the reference’s `postProcess`.

8. **Embedded templates**  
   Use `embed` so templates ship inside the binary:

   ```go
   //go:embed templates/*
   var templatesFS embed.FS
   ```
   Then copy from `templatesFS` to target dir (no external `templates/` dir required at runtime).

9. **Dry-run / diff**  
   `--dry-run`: print which files would be created and which placeholders would be set, without writing.

10. **Update existing project**  
    `--upgrade` or `--add=auth`: add a template (e.g. auth) into an existing project with merge and placeholder substitution.

---

## Minimal Go Skeleton (What to Implement First)

1. **main.go**  
   Parse flags (e.g. `--name`, `--yes`), call `cli.Run(cfg)`.

2. **cli.Run**  
   If interactive, run prompts and fill config; validate (auth ⇒ backend, db ⇒ backend); call `generator.Generate(config, targetDir)`; print “cd <dir> and …”.

3. **generator.Generate**  
   Create target dir; resolve template list from config; for each, `copier.CopyTemplate(source, dest)`; build context map; `replacer.ReplacePlaceholders(targetDir, context)`; run post-process (auth wiring, go.mod merge).

4. **copier**  
   Recursive copy; if dest file exists and is `go.mod` or `package.json`, merge deps/module and write back.

5. **replacer**  
   `filepath.WalkDir` over target dir; for each non-binary file, replace all `__KEY__` from context.

6. **Prompts**  
   Use survey: project name, backend (none/gin/echo/…), frontend (none/react-vite/…), auth (none/jwt/…), database (none/postgres/…). Write into a `Config` struct.

7. **Templates**  
   Start with `templates/base` and one backend (e.g. `templates/backend/gin/template/`) with a `main.go` and `go.mod` containing `__PROJECT_NAME__` and `__MODULE_PATH__`.

Once this works, add more backends, auth, DB, then non-interactive mode, embed, and the “more functionality” items above. This gives you a Go version of the reference with room to grow.
