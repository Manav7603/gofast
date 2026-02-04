# __PROJECT_NAME__

This project was generated using `create-boiler-plate`.

## Project Structure

```
__PROJECT_NAME__/
├── frontend/          # React frontend application
├── backend/           # Node.js backend API
├── docker-compose.yml # Docker services configuration
└── .env.example       # Environment variables template
```

## Setup Instructions

### Prerequisites

- Node.js >= 18
- Docker and Docker Compose (if using database)

### Getting Started

1. **Install dependencies**

   Frontend:
   ```bash
   cd frontend
   npm install
   ```

   Backend:
   ```bash
   cd backend
   npm install
   ```

2. **Configure environment variables**

   Copy `.env.example` to `.env` in both frontend and backend directories:
   ```bash
   cp .env.example frontend/.env
   cp .env.example backend/.env
   ```

   Update the values as needed.

3. **Start database (if applicable)**

   ```bash
   docker-compose up -d
   ```

4. **Run migrations (if applicable)**

   ```bash
   cd backend
   npm run migrate
   ```

5. **Start development servers**

   Backend:
   ```bash
   cd backend
   npm run dev
   ```

   Frontend:
   ```bash
   cd frontend
   npm run dev
   ```

## Available Scripts

### Frontend

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build

### Backend

- `npm run dev` - Start development server with hot reload
- `npm start` - Start production server

## Environment Variables

### Frontend

- `VITE_API_URL` - Backend API URL (default: http://localhost:__BACKEND_PORT__)

### Backend

- `PORT` - Server port (default: __BACKEND_PORT__)
- `NODE_ENV` - Environment (development/production)
- `DATABASE_URL` - PostgreSQL connection string (if using database)
- `GOOGLE_CLIENT_ID` - Google OAuth client ID (if using auth)
- `GOOGLE_CLIENT_SECRET` - Google OAuth client secret (if using auth)
- `JWT_SECRET` - JWT signing secret (if using JWT auth)
- `SESSION_SECRET` - Session secret (if using SSO auth)

## Authentication Setup

### Google OAuth

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select existing one
3. Enable Google+ API
4. Create OAuth 2.0 credentials
5. Add authorized redirect URIs:
   - `http://localhost:__BACKEND_PORT__/auth/google/callback`
6. Copy client ID and secret to `.env`

## Tech Stack

- **Frontend**: React, Vite
- **Backend**: Node.js, Express
- **Database**: PostgreSQL (Docker)
- **Authentication**: Google OAuth

## License

MIT



