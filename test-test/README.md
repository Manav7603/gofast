# test-test

Generated with **Go Boilerplate** – backend (gin), optional database, auth, CRUD, and frontend.

## What's included

- **Backend:** Gin
- **Database:** None
- **Auth:** None
- **CRUD:** Basic items API
- **Frontend:** React (Vite)


## Project structure

```
test-test/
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

4. **Frontend**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   App: `http://localhost:5173`


## Environment variables

- `PORT` – server port (default: 8080)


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


## License

MIT
