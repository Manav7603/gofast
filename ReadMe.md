# Go Boilerplate

CLI to generate full-stack Go projects: **backend** (Gin, Fiber, or Echo), **database** (PostgreSQL, MySQL, MongoDB), **authentication** (Google OAuth), **basic CRUD**, and a **single basic React frontend**.

---

## Install

```bash
go build -o goboilerplate .
# or: go install .
```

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

- **Backend:** Go server with `/health`, `/api`, and (if chosen) DB connection, auth stubs, CRUD `/api/items`.
- **Frontend (optional):** Single React + Vite app that talks to the backend.
- **README.md:** Describes the stack and setup for your choices.
- **HOW_TO_USE.md:** How to run and use the generated project (API, env vars, CRUD, auth).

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

## How to use this repo (development)

1. **Build the CLI:** `go build -o goboilerplate .`
2. **Run interactively:** `./goboilerplate` and answer the prompts.
3. **Run with flags:** e.g. `./goboilerplate -name=my-app -backend=gin -database=postgres -crud -frontend`
4. **Templates:** Edit files under `templates/` and rebuild; the CLI embeds them. From the repo root you can also run `go run . -name=out -backend=gin` and it will use the local `templates/` directory if present.

---

## License

MIT
