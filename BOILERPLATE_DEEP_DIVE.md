# How the Go Boilerplate Works — Extreme Detail

This document explains **every layer** of the Go boilerplate: what each piece does, why it’s designed that way, and how the pieces fit together.

---

## 1. What the Boilerplate Is

The project is a **CLI project generator**. You run it (interactively or with flags), it asks or infers choices (backend, database, auth, CRUD, frontend), then it **generates a new project directory** by:

1. Copying **composable templates** (base + backend + optional db/auth/crud/frontend)
2. **Replacing placeholders** (e.g. `__PROJECT_NAME__`, `__DB_INIT__`) with real values and code snippets
3. **Post-processing**: removing unused backend-specific files, writing `.env` and `.env.example`

So the “why it works” is: **templates + context map + copy → replace → prune → env files**.

---

## 2. Entry Point: `main.go`

**Location:** `main.go`

**Responsibilities:**

1. **Parse flags** for non-interactive mode:
   - `--name` → project name (if set, no prompts)
   - `--backend` (gin/fiber/echo)
   - `--database` (none/postgres/mysql/mongodb)
   - `--auth` (none/google)
   - `--refresh-token` (for Google OAuth)
   - `--crud` / `--frontend` (booleans)

2. **Decide template source (FS):**
   - Default: use **embedded** templates (`templatesFS` from `embed.go`).
   - If a **local directory** `templates` exists in the current working directory, use `os.DirFS(".")` so you can develop/edit templates without rebuilding the binary.

3. **Build config when non-interactive:**  
   If `--name` is set, build a `config.Config` from flags, sanitize project name, validate backend/database/auth, then call `cli.Run(templates, cfg)`.

4. **Call CLI:**  
   `cli.Run(templatesFS_or_DirFS, cfg)`. If `cfg` is `nil`, the CLI will prompt; otherwise it uses the provided config.

**Why it works:**  
Single entry point; flags enable scripts/CI; FS abstraction lets you ship one binary (embed) or use local templates during development.

---

## 3. Embedding: `embed.go`

**Location:** `embed.go`

```go
//go:embed all:templates
var templatesFS embed.FS
```

**What this does:**

- At **compile time**, the Go tool embeds the entire `templates/` directory tree into the binary.
- At **runtime**, `templatesFS` is an `fs.FS` whose root contains paths like:
  - `templates/base/.gitignore`
  - `templates/base/README.md`
  - `templates/backend/gin/template/main.go`
  - `templates/db/postgres/init_snippet.txt`
  - etc.

**Why it works:**

- You can distribute a **single binary**; no need to ship a `templates/` folder.
- The rest of the code uses `fs.FS` (interface), so it doesn’t care whether the FS is embedded or `os.DirFS(".")`.

**Important:**  
The `all:` in `all:templates` means “embed everything under `templates` including `.gitignore` and other dotfiles.”

---

## 4. Configuration: `internal/config/config.go`

**Role:**  
Central definition of **what can be generated** and **what the user chose**.

**Constants:**

- **Backends:** `gin`, `fiber`, `echo` (must match template folder names under `templates/backend/`).
- **Databases:** `""` (none), `postgres`, `mysql`, `mongodb`.
- **Auth:** `""` (none), `google`.

**Struct `Config`:**

- `ProjectName` — sanitized directory name.
- `ModulePath` — e.g. `example.com/my-app` for Go modules.
- `Backend` / `Database` / `Auth` — chosen options.
- `UseRefreshToken` — for Google OAuth (refresh token flow).
- `IncludeCRUD` / `IncludeFrontend` — booleans.
- `Env` — map of env vars (PORT, DATABASE_URL, GOOGLE_*) collected interactively and written to `backend/.env`.

**Validation:**  
`IsValidBackend`, `IsValidDatabase`, `IsValidAuth` ensure only supported values are used so template paths and snippet names never point to missing options.

**SanitizeProjectName:**  
Strips/rewrites characters so the project name is safe for directories and Go module paths (letters, numbers, `-`, `_`; spaces/dots → `-`; default `"my-app"` if empty).

**Why it works:**  
One struct carries the full “recipe” for generation; validation prevents invalid combinations and broken paths.

---

## 5. CLI Orchestration: `internal/cli/cli.go`

**Role:**  
Orchestrate: welcome → (optional) prompts → validate → generate → print next steps.

**Flow:**

1. **Welcome message** (e.g. “Go Boilerplate – backend-focused generator”).
2. **If `cfg == nil` (interactive):**
   - Call `prompts.Ask()` → get `Answers`.
   - Map answers to `Config` (project name sanitized, backend/database/auth from choice maps).
   - Call `prompts.AskEnv(cfg)` to collect PORT, DATABASE_URL, Google OAuth keys, etc., and set `cfg.Env`.
3. **Validation:**  
   Check backend, database, and auth with `config.IsValid*`; return error if invalid.
4. **Target directory:**  
   `./<ProjectName>`.
5. **Generate:**  
   `generator.Generate(cfg, targetDir, templatesRoot)`.
6. **Success message and “Next steps”:**  
   e.g. `cd <name>`, `cd backend && go mod tidy && go run .`, and optionally frontend commands.

**Why it works:**  
CLI stays thin: it only gathers input (or accepts it via flags from `main`), validates, and delegates all file/template logic to the generator.

---

## 6. Prompts: `internal/prompts/prompts.go`

**Role:**  
Interactive questions and mapping from “display labels” to internal config values.

**Libraries:**  
Uses `github.com/AlecAivazis/survey/v2` for inputs, selects, and confirms.

**Ask():**

- Asks: project name, backend (Gin/Fiber/Echo), database (None/PostgreSQL/MySQL/MongoDB), auth (None/Google OAuth), refresh token (for Google), include CRUD, include frontend.
- Validates project name (non-empty, safe characters).
- Returns an `Answers` struct; CLI maps it to `Config` using `BackendToConfig`, `DatabaseToConfig`, `AuthToConfig` so internal values are always `gin`, `postgres`, `google`, etc.

**AskEnv(cfg):**

- Always asks PORT (default 8080).
- If database chosen: asks DATABASE_URL with a sensible default per DB (e.g. Postgres, MySQL, MongoDB).
- If auth = Google: asks GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET (secret as password prompt).
- Returns a `map[string]string` written later to `backend/.env`.

**Why it works:**  
Users see friendly labels; the rest of the app sees stable identifiers that match template and snippet paths.

---

## 7. Generator: `internal/generator/generator.go`

**Role:**  
Create the project directory, copy the right templates in order, build a **context map** (placeholders → values/snippets), run the replacer, then write `.env` and `.env.example`.

**Constant:**  
`templatePrefix = "templates/"` — all paths into the FS are under this prefix.

**Step-by-step:**

### 7.1 Create target directory

- Abs path of `targetDir`; if it already exists, return error.
- `os.MkdirAll(targetDir, 0755)`.

### 7.2 Build context map

`buildContext(cfg, templatesRoot)` returns `map[string]string` used by the replacer:

- **Fixed:** `__PROJECT_NAME__`, `__MODULE_PATH__`, `__BACKEND__`, `__BACKEND_PORT__`, `__FRONTEND_PORT__`.
- **Optional blocks (often code):**  
  `__EXTRA_IMPORTS__`, `__DB_INIT__`, `__STORE_INIT__`, `__AUTH_MIDDLEWARE__`, `__AUTH_ROUTES__`, `__CRUD_ROUTES__`.
- **Docs/instructions:**  
  `__FEATURES_LIST__`, `__SETUP_INSTRUCTIONS__`, `__ENV_VARS__`, `__API_ENDPOINTS__`, `__HOW_TO_USE__`, `__DATABASE_LABEL__`, `__DATABASE_NOTE__`, `__AUTH_LABEL__`, `__ENV_VARS__`, `__HOW_TO_USE__`.

**How snippet placeholders are filled:**

- **Database:**  
  If `cfg.HasDatabase()`: `__DB_INIT__` = contents of `templates/db/<db>/init_snippet.txt`; `__EXTRA_IMPORTS__` gets `"log"` for `log.Fatal`.
- **Store (CRUD):**  
  If CRUD + DB: `__STORE_INIT__` = `db/<db>/store_init_snippet.txt`.  
  If CRUD and no DB: `__STORE_INIT__` = `crud/basic/store_init_memory.txt`.
- **Auth:**  
  If `cfg.HasAuth()`: `__AUTH_MIDDLEWARE__` = `auth/google/middleware_<backend>.txt`, `__AUTH_ROUTES__` = `auth/google/routes_<backend>.txt`.
- **CRUD routes:**  
  If CRUD: `__CRUD_ROUTES__` = `crud/basic/routes_<backend>.txt`.

So the **same** `main.go` template (e.g. Gin) gets different **injected** code depending on database, auth, and CRUD. That’s why one template file can serve many combinations.

### 7.3 Copy templates in order

Order matters because later copies **overwrite or add** files into the same directory (e.g. `backend/`):

1. **Base**  
   `templates/base` → `targetDir`.  
   Adds `.gitignore`, root `README.md`, etc.

2. **Backend**  
   `templates/backend/<Backend>/template` → `targetDir/backend`.  
   Puts the core server (e.g. `main.go`, `go.mod`).

3. **Database (optional)**  
   `templates/db/<Database>/template` → `targetDir/backend`.  
   Adds `db.go`, `store_<db>.go`, etc.

4. **Auth (optional)**  
   `templates/auth/<Auth>/template` → `targetDir/backend`.  
   Adds auth packages; then **post-process**: delete `auth_<other>.go` for backends not chosen (e.g. keep `auth_gin.go`, remove `auth_echo.go`, `auth_fiber.go`).

5. **CRUD (optional)**  
   `templates/crud/basic/template` → `targetDir/backend`.  
   Adds CRUD handlers and store; then delete `handlers_<other>.go` so only the selected backend’s handlers remain.

6. **Frontend (optional)**  
   `templates/frontend/react-basic/template` → `targetDir/frontend`.

So “why it works”: **layered copy** + **pruning** so only one backend variant (and one DB, one auth) is present in the final project.

### 7.4 Replace placeholders

- `replacer.Replace(targetDir, context)` walks the whole tree and, in every **text** file, replaces each key in `context` with its value (e.g. `__PROJECT_NAME__` → `my-app`, `__DB_INIT__` → contents of init_snippet.txt).
- Binary extensions (images, fonts, etc.) are skipped so we don’t corrupt binaries.

### 7.5 Write env files

- If `cfg.Env` has entries: write `backend/.env` from `buildEnvFileContent(cfg)` (PORT, DATABASE_URL, Google keys, FRONTEND_URL, JWT_SECRET, USE_REFRESH_TOKEN, etc.).
- Write `backend/.env.example` from `buildEnvExampleContent(cfg)` with placeholders and comments so users know what to set.

**Why it works:**  
Generator is the only place that knows the full recipe (config + template paths + snippet paths). It composes everything in a fixed order, then one global replace pass makes the project consistent (module name, ports, and injected code).

---

## 8. Copier: `internal/copier/copier.go`

**Role:**  
Copy a **subtree** from an `fs.FS` into a destination directory. Used for both embedded and local-DirFS.

**Signature:**  
`CopyFSFromRoot(src fs.FS, rootPath, destDir string)`  
Example: `CopyFSFromRoot(templatesRoot, "templates/base", "./my-app")`.

**Why “FromRoot”:**  
`embed.FS` (and `os.DirFS`) don’t let you “open” a subdirectory as an `fs.FS` in the standard library in a simple way. So we walk from the **root** of the FS (`"."`) and only process entries **under** `rootPath`.

**Algorithm:**

1. Normalize `rootPath` (trim `./`). Prefix = `rootPath + "/"`.
2. `fs.WalkDir(src, ".", ...)` — walk from FS root.
3. For each path:
   - Consider it only if `path == rootPath` or `path` has prefix `rootPath/` (`underRoot`).
   - If it’s a directory **not** under root and not an ancestor of root, `fs.SkipDir` to avoid copying unrelated trees.
   - Compute `rel` = path relative to `rootPath` (so we don’t create `my-app/templates/base/...` but `my-app/...`).
   - Destination file = `filepath.Join(destDir, rel)`.
   - If directory: `os.MkdirAll(fullDest, 0755)`.
   - If file: `copyFile(src, path, fullDest)` — open from FS, create parent dirs, write contents.

**copyFile:**  
Opens `srcPath` from `src`, creates `destPath` and parent dirs, `io.Copy` from FS to disk.

**Why it works:**  
One function handles any “copy this template subtree into this folder” for both embedded and local FS, and produces a flat destination tree without the `templates/backend/gin/template` prefix in the output.

---

## 9. Replacer: `internal/replacer/replacer.go`

**Role:**  
Walk a directory tree and, in every **text** file, replace every occurrence of each key in a map with its value.

**Algorithm:**

1. `filepath.WalkDir(dir, ...)` over the generated project.
2. Skip directories (no replacement).
3. Skip “binary” extensions (e.g. `.png`, `.jpg`, `.woff`, `.exe`, …) to avoid corrupting binaries.
4. For each other file: `replaceInFile(path, context)`:
   - Read entire file.
   - For each `k, v` in context, if content contains `k`, replace all occurrences with `v`.
   - Only write back if at least one replacement was made.

**Why it works:**  
Placeholders are designed to be unique (e.g. `__PROJECT_NAME__`, `__DB_INIT__`). One pass over the whole project makes the output consistent; skipping binaries keeps images/fonts intact.

---

## 10. How the Templates Are Designed

### 10.1 Placeholder-based injection

**Example: `templates/backend/gin/template/main.go`**

- Contains literal placeholders: `__EXTRA_IMPORTS__`, `__DB_INIT__`, `__STORE_INIT__`, `__AUTH_MIDDLEWARE__`, `__CRUD_ROUTES__`, `__AUTH_ROUTES__`.
- **Before replace:**  
  Some are empty (e.g. no DB → `__DB_INIT__` = ""), some are multi-line snippets (e.g. `__CRUD_ROUTES__` = contents of `routes_gin.txt`).
- **After replace:**  
  You get valid Go: either nothing (empty string) or the exact code needed for that backend + DB + auth + CRUD.

So one `main.go` serves **all** combinations; the **context map** is the only thing that changes.

### 10.2 Snippet files (per backend / per DB)

- **Backend-specific:**  
  e.g. `auth/google/middleware_gin.txt`, `auth/google/routes_gin.txt`, `crud/basic/routes_gin.txt`.  
  Generator picks the one matching `cfg.Backend` and reads it into `__AUTH_MIDDLEWARE__`, `__AUTH_ROUTES__`, `__CRUD_ROUTES__`.

- **DB-specific:**  
  `db/postgres/init_snippet.txt`, `db/postgres/store_init_snippet.txt`.  
  Same idea: only the chosen DB’s snippets are read into `__DB_INIT__` and `__STORE_INIT__`.

### 10.3 Multi-backend template files and pruning

- Auth and CRUD templates ship **all** backend variants: `auth_gin.go`, `auth_echo.go`, `auth_fiber.go`, and `handlers_gin.go`, etc.
- After copy, the generator **deletes** the files that don’t match `cfg.Backend`.  
So the final project has only one backend’s auth and one backend’s handlers.  
**Why:**  
Easier to maintain one template set that covers Gin/Echo/Fiber; pruning is a simple, reliable post-step.

### 10.4 Base and docs

- `templates/base/README.md` (and similar) use placeholders like `__PROJECT_NAME__`, `__BACKEND__`, `__FEATURES_LIST__`, `__SETUP_INSTRUCTIONS__`, `__ENV_VARS__`, `__API_ENDPOINTS__`.  
- `buildContext` fills these with generated text (feature list, setup steps, env list, API list) so the generated README is accurate for the chosen stack.

---

## 11. End-to-End Example (Why It All Works)

**User runs:**  
`goboilerplate --name=my-api --backend=gin --database=postgres --auth=google --crud --frontend`

1. **main.go**  
   Builds `Config`, validates, passes `cfg` and embedded `templatesFS` to `cli.Run`.

2. **cli.Run**  
   No prompts (cfg set). Validates, calls `generator.Generate(cfg, "./my-api", templatesFS)`.

3. **generator.Generate**  
   - Creates `./my-api`, then `./my-api/backend`.
   - **Context:**  
     `__DB_INIT__` = postgres init snippet, `__STORE_INIT__` = postgres store snippet, `__AUTH_MIDDLEWARE__` = middleware_gin.txt, `__AUTH_ROUTES__` = routes_gin.txt, `__CRUD_ROUTES__` = routes_gin.txt, plus project name, module path, docs placeholders.
   - Copies: base → my-api; backend/gin/template → backend; db/postgres/template → backend; auth/google/template → backend; removes auth_echo.go, auth_fiber.go; crud/basic/template → backend; removes handlers_echo.go, handlers_fiber.go; frontend/react-basic/template → frontend.
   - Replaces all placeholders in the tree.
   - Writes backend `.env.example`; if env was collected (interactive), writes `.env` too.

4. **Result**  
   A runnable project: correct `main.go` with DB init, Postgres store, Gin auth middleware and routes, Gin CRUD routes, and a React frontend; README and env docs match the choices.

---

## 12. Summary Table

| Component   | Responsibility |
|------------|----------------|
| **main.go** | Flags, choose FS (embed vs DirFS), build config when non-interactive, call CLI. |
| **embed.go** | Ship templates inside the binary. |
| **config**   | Config struct, validation, sanitization, constants for backend/db/auth. |
| **cli**      | Welcome, optional prompts → config, validate, call generator, print next steps. |
| **prompts**  | Interactive questions and env (PORT, DB URL, Google OAuth); map labels → config values. |
| **generator**| Create dirs, build context (including snippet loading), copy templates in order, prune unused backend files, replace placeholders, write .env and .env.example. |
| **copier**   | Copy a subtree from any fs.FS into a destination directory. |
| **replacer** | Walk tree, replace placeholder keys with values in text files; skip binaries. |
| **templates**| Composable dirs and snippet files; placeholders in main.go and docs; one backend chosen by pruning. |

**Why it works:**  
Clear separation (CLI → config/prompts → generator → copier/replacer), a single context map driving both code injection and docs, and a fixed copy order + pruning so the output is a consistent, single-stack project every time.
