# Go Boilerplate

CLI to generate full-stack Go projects: **backend** (Gin, Fiber, or Echo), **database** (PostgreSQL, MySQL, MongoDB), **authentication** (Google OAuth), **basic CRUD**, and a **single basic React frontend**.

---

## Two different things (don’t mix them up)

| What | Where | Commands |
|------|--------|----------|
| **1. The generator (this repo)** | This codebase. It’s a **tool** that creates new projects. | `go build -o goboilerplate .` → `./goboilerplate` (or `./goboilerplate -name=my-app ...`) |
| **2. The generated project** | A **new folder** (e.g. `my-app/`) that the generator created. It’s a separate Go (and maybe Node) project. | `cd my-app/backend && go mod tidy && go run .` |

- **Build + run the generator:** you get a binary `goboilerplate`. When you run it, it **creates** a new project directory.
- **go mod tidy / go run:** you do that **inside the generated project’s backend**, not in this repo. That runs the API you just generated.

So: **build boilerplate** → **run ./goboilerplate** (creates e.g. `my-app/`) → **cd my-app/backend** → **go mod tidy** → **go run .**

---

## Install (on this machine)

```bash
go build -o goboilerplate .
# or: go install .
```

**Publishing:** To publish so others (or you on another machine) can run `go install ...` and use it from the terminal, see **[PUBLISHING.md](PUBLISHING.md)**.

---

## Using it on another laptop / “deploying” the generator

This is **not** like an npm package. There is no `npm install -g goboilerplate`. You have a few options:

1. **Copy the binary**  
   Build once: `go build -o goboilerplate .`  
   Copy the `goboilerplate` file to the other laptop (same OS/architecture). Put it in a folder that’s in your PATH, or run it with `./goboilerplate`. The templates are **embedded** in the binary, so no extra files are needed.

2. **Clone and build on the other laptop**  
   Clone this repo on the other machine, then:
   ```bash
   cd Goboilerplate
   go build -o goboilerplate .
   ./goboilerplate -name=my-app -backend=gin
   ```
   You need Go installed there.

3. **Install from a published module**  
   If you publish this repo as a Go module (e.g. push to GitHub and set `go.mod` to `module github.com/yourusername/Goboilerplate`), anyone with Go can run:
   ```bash
   go install github.com/yourusername/Goboilerplate@latest
   ```
   That downloads the code, builds it, and puts the binary in `$HOME/go/bin`. They run `goboilerplate` (if that directory is in PATH). So yes: **publish the module → `go install` works.** (Note: the command is `go install`, not `gp install`.)

4. **Distribute a release binary**  
   Build for different OS/arch (e.g. `GOOS=linux GOARCH=amd64 go build -o goboilerplate .`), upload the binaries to GitHub Releases (or similar). Users download the right file and run it; no Go required on their machine.

**Summary:** It’s a **single executable**. No separate “install” step like npm; you either build from source or copy/download the binary. The binary is self-contained (templates are inside it).

---

## How does Go know which file to run?

When you run `go build -o goboilerplate .` or `./goboilerplate`:

- **Entry point:** In Go, the program starts at `func main()`. Only **`package main`** can have `main()`.
- **What gets built:** `go build .` compiles **all** `.go` files in the **current directory** (the `.`) that are `package main`. So `main.go` and `embed.go` are compiled together into one binary. The linker uses the `main()` defined in `main.go` as the entry point.
- **Output name:** The `-o goboilerplate` flag is what names the binary. When you run `./goboilerplate`, the OS runs that file; the Go runtime inside it starts at that `main()`.

So: **one directory, `package main`, one `main()`** → one executable. No “which file” config; Go’s rule is “main package + main function.”

---

## Usage

### Interactive (recommended)

```bash
./goboilerplate
```

You will be asked:

- **Project name**
- **Backend:** Gin, Fiber, or Echo
- **Database:** None, PostgreSQL, MySQL, or MongoDB
- **Authentication:** None or Google OAuth
- **Include basic CRUD example?** (yes/no)
- **Include basic React frontend?** (yes/no)
- **Env values** (only in interactive mode): PORT, and if you chose database or Google auth — DATABASE_URL, GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET. These are written to **backend/.env** so the backend runs without missing-env errors.

### Non-interactive (flags)

```bash
./goboilerplate -name=my-app -backend=gin
./goboilerplate -name=my-api -backend=fiber -database=postgres -auth=google -crud -frontend
```

| Flag        | Description                          | Example values                    |
|------------|--------------------------------------|-----------------------------------|
| `-name`    | Project name (required for non-interactive) | `my-app`                    |
| `-backend` | Backend framework                    | `gin`, `fiber`, `echo`            |
| `-database`| Database                             | `none`, `postgres`, `mysql`, `mongodb` |
| `-auth`         | Authentication                       | `none`, `google`                  |
| `-refresh-token`| Use refresh token (when auth=google)  | `true`, `false` (default: false)  |
| `-crud`         | Include basic CRUD example           | `true`, `false` (default: true)   |
| `-frontend`     | Include basic React frontend         | `true`, `false` (default: true)   |

---

## What gets generated

- **Backend:** Go server with `/health`, `/api`, and (if chosen) DB connection, auth, CRUD `/api/items`.
- **Users table (when Auth + Database):** A `users` table is created and Google OAuth callbacks upsert a user (by email/google_id). JWT includes `user_id` (Sub). CRUD items are **scoped per user**: each item has `user_id`, and list/get/update/delete filter by the logged-in user. Without auth, CRUD is global (no user filter).
- **Frontend (optional):** Single React + Vite app that talks to the backend.
- **README.md** and **HOW_TO_USE.md:** Describe the stack, setup, API, and env vars.

---

## Run a generated project

```bash
cd <project-name>
cd backend && go mod tidy && go run .
# If you included frontend:
cd frontend && npm install && npm run dev
```

Backend: `http://localhost:8080`  
Frontend: `http://localhost:5173`

---

## Backends

| Backend | Package |
|--------|---------|
| Gin    | [github.com/gin-gonic/gin](https://github.com/gin-gonic/gin) |
| Fiber  | [github.com/gofiber/fiber/v2](https://github.com/gofiber/fiber/v2) |
| Echo   | [github.com/labstack/echo/v4](https://github.com/labstack/echo/v4) |

---

## Optional enhancements (not included yet)

You can extend the templates to add:

- **Structured logging:** e.g. [zerolog](https://github.com/rs/zerolog) or [zap](https://go.uber.org/zap) with request logging middleware (method, path, status, duration).
- **Request validation:** e.g. [go-playground/validator](https://github.com/go-playground/validator) for body validation (similar in spirit to Zod on the frontend).

These would be optional prompts (e.g. “Include structured logging?”) and extra snippets in the generator.

---

## How to use this repo (development)

1. **Build the CLI:** `go build -o goboilerplate .`
2. **Run interactively:** `./goboilerplate` and answer the prompts.
3. **Run with flags:** e.g. `./goboilerplate -name=my-app -backend=gin -database=postgres -crud -frontend`
4. **Templates:** Edit files under `templates/` and rebuild; the CLI embeds them. From the repo root you can also run `go run . -name=out -backend=gin` and it will use the local `templates/` directory if present.

---

## License

MIT
