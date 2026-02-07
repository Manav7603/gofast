# How to use gofast13

This file describes how to run and use the generated project based on your chosen options.

## Quick start

```bash
cd backend && go mod tidy && go run .
```

## API examples

- Health: `curl http://localhost:8080/health`
- API: `curl http://localhost:8080/api`
- Create item: `curl -X POST http://localhost:8080/api/items -H 'Content-Type: application/json' -d '{"id":"1","title":"First"}'`
- List items: `curl http://localhost:8080/api/items`

## Frontend

```bash
cd frontend && npm install && npm run dev
```


## Backend (gin)

- Default port: **8080**
- Health: `GET http://localhost:8080/health`
- API: `GET http://localhost:8080/api`

## Database (PostgreSQL)

Configure via `DATABASE_URL` in `db.go`. Run your database locally or with Docker, then set the connection string.

## Authentication (Google OAuth)

When Google OAuth is selected, the backend uses **JWT** for the session (access token, 24h). It implements `/auth/google`, `/auth/google/callback`, `/auth/me`, and optionally `POST /auth/refresh` when `USE_REFRESH_TOKEN=true`. Set `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and optionally `JWT_SECRET` in `.env`.

**Redirect URI (fixes "redirect_uri_mismatch"):** The redirect URI is your **backend** URL, not the frontend. In Google Cloud Console → Credentials → your OAuth 2.0 client → **Authorized redirect URIs**, add exactly: `http://localhost:8080/auth/google/callback` (default). If you run the backend on another port, use `http://localhost:PORT/auth/google/callback` (same as your `PORT`). If you set `BACKEND_URL` (e.g. `https://api.example.com`), use `BACKEND_URL/auth/google/callback` with **no trailing slash**. The value must match exactly what the backend uses.

When the backend starts with Google auth configured, it logs the redirect URI it is using—copy that into Google Console if unsure. Then use **Login with Google** in the frontend to sign in.

## CRUD

If you included CRUD, the `/api/items` endpoints are ready. Use in-memory storage by default; switch to DB in `crud.go` and handlers when you have a database.

## Frontend

If you included the frontend:

- `cd frontend && npm install && npm run dev`
- App runs at **http://localhost:5173**
- It proxies `/api`, `/health`, and `/auth` to the backend (port 8080).

## Troubleshooting

- **Port in use:** Set `PORT=3000` (or another port) before `go run .`
- **Database connection:** Ensure the DB is running and `DATABASE_URL` is correct
- **Go mod:** Run `go mod tidy` in `backend/` after generation
