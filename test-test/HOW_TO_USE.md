# How to use test-test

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

## Database (None)

Not included.

## Authentication (None)

None routes and middleware are stubbed in `auth.go`. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, then implement the handlers and middleware in `auth.go` using Google OAuth docs.

## CRUD

If you included CRUD, the `/api/items` endpoints are ready. Use in-memory storage by default; switch to DB in `crud.go` and handlers when you have a database.

## Frontend

If you included the frontend:

- `cd frontend && npm install && npm run dev`
- App runs at **http://localhost:5173**
- It proxies `/api` and `/health` to the backend (port 8080).

## Troubleshooting

- **Port in use:** Set `PORT=3000` (or another port) before `go run .`
- **Database connection:** Ensure the DB is running and `DATABASE_URL` is correct
- **Go mod:** Run `go mod tidy` in `backend/` after generation
