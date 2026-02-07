# gofast12

Generated with **Go Boilerplate** – backend (gin), optional database, auth, CRUD, and frontend.

## What's included

- **Backend:** Gin
- **Database:** PostgreSQL
- **Auth:** Google OAuth
- **CRUD:** Basic items API
- **Frontend:** React (Vite)


## Project structure

```
gofast12/
├── backend/          # Go gin API
│   ├── main.go
│   ├── go.mod
│   ├── db.go        # (if database selected)
│   ├── auth.go      # (if auth selected)
│   └── crud.go      # (if CRUD selected)
├── frontend/        # React + Vite (if selected)
└── README.md
```

## Setup

1. **Backend**
   ```bash
   cd backend
   go mod tidy
   go run .
   ```
   Server: `http://localhost:8080`

2. **Database**
   Set `DATABASE_URL` (see Environment variables below). Start PostgreSQL/MySQL/MongoDB locally or with Docker.

3. **Auth (Google)**
   Session uses **JWT** (access token, 24h). Set `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and optionally `JWT_SECRET` in `.env`. In Google Cloud Console → Credentials → your OAuth client, add **Authorized redirect URI** = your **backend** URL + `/auth/google/callback` (e.g. `http://localhost:8080/auth/google/callback`; no trailing slash). If you use a different port, the redirect URI must use that same port (or set `BACKEND_URL`). The backend logs the redirect URI on startup—use that exact value in Google Console to avoid `redirect_uri_mismatch`. Optionally set `USE_REFRESH_TOKEN=true` for refresh token flow (frontend can get new access tokens without re-login).

4. **Frontend**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   App: `http://localhost:5173`


## Environment variables

- `PORT` – server port (default: 8080)
- `DATABASE_URL` – connection string for PostgreSQL
- `GOOGLE_CLIENT_ID` – Google OAuth client ID
- `GOOGLE_CLIENT_SECRET` – Google OAuth client secret
- `JWT_SECRET` – (optional) JWT signing secret; defaults to GOOGLE_CLIENT_SECRET or a placeholder
- `USE_REFRESH_TOKEN` – (optional) set to `true` to enable refresh token flow (longer sessions)
- `BACKEND_URL` – (optional) base URL of backend for OAuth redirect; if unset, uses `http://localhost:PORT`


A **`.env.example`** file is generated in `backend/`. Copy it to `backend/.env` and set the values:

```bash
cd backend
cp .env.example .env
# Edit .env with your values
```

## API endpoints

- `GET /health` – health check
- `GET /api` – example message
- `GET /api/items` – list items
- `GET /api/items/:id` – get item
- `POST /api/items` – create item (JSON: `{"id":"1","title":"Item 1"}`)
- `PUT /api/items/:id` – update item
- `DELETE /api/items/:id` – delete item
- `GET /auth/google` – start Google login
- `GET /auth/google/callback` – OAuth callback
- `GET /auth/me` – current user (Bearer JWT)
- `POST /auth/refresh` – exchange refresh token for new JWT (body: `{"refresh_token":"..."}`)


## License

MIT
