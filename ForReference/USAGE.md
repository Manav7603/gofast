# Usage Guide - create-boiler-plate

## Installation & Usage

### Via npx (Recommended)
```bash
npx create-boiler-plate
```

### Via npm link (Development)
```bash
cd create-boiler-plate
npm install
npm link
create-boiler-plate
```

## CLI Flow

The tool will prompt you with the following questions in order:

1. **Project name** - Name of your project (alphanumeric, dashes, underscores)
2. **Frontend framework** - Currently supports React (Vite, JavaScript)
3. **Backend** - Yes/No
   - If Yes: Select Node.js (Express)
   - Database - Yes/No
     - If Yes: Select PostgreSQL (Docker)
4. **Authentication** - Yes/No (only if backend is enabled)
   - If Yes: Select Google OAuth (JWT) or Google OAuth (SSO)

## Configuration Examples

### Full Stack with JWT Auth
- Frontend: React
- Backend: Node.js Express
- Database: PostgreSQL
- Auth: Google OAuth (JWT)

**Output Structure:**
```
my-app/
├── frontend/
├── backend/
├── migrations/
├── docker-compose.yml
└── README.md
```

### Frontend Only
- Frontend: React
- Backend: No

**Output Structure:**
```
my-app/
├── frontend/
└── README.md
```

### Backend with Database, No Auth
- Frontend: React
- Backend: Node.js Express
- Database: PostgreSQL
- Auth: No

**Output Structure:**
```
my-app/
├── frontend/
├── backend/
├── migrations/
├── docker-compose.yml
└── README.md
```

## Post-Generation Steps

After the project is generated:

1. Navigate to the project:
   ```bash
   cd your-project-name
   ```

2. Install dependencies:
   ```bash
   cd frontend && npm install
   cd ../backend && npm install  # if backend was selected
   ```

3. Configure environment variables:
   ```bash
   cp frontend/.env.example frontend/.env
   cp backend/.env.example backend/.env  # if backend was selected
   ```

4. Start Docker services (if database was selected):
   ```bash
   docker-compose up -d
   ```

5. Configure Google OAuth (if auth was selected):
   - Visit [Google Cloud Console](https://console.cloud.google.com/)
   - Create OAuth 2.0 credentials
   - Add redirect URI: `http://localhost:5000/auth/google/callback`
   - Copy Client ID and Secret to `backend/.env`

6. Start development servers:
   ```bash
   # Terminal 1 - Frontend
   cd frontend
   npm run dev

   # Terminal 2 - Backend (if selected)
   cd backend
   npm run dev
   ```

## Features

### Frontend (React + Vite)
- Modern React 18 setup
- React Router for navigation
- Hot Module Replacement (HMR)
- Auth hook placeholder (`useAuth`)
- Environment-based API URL configuration

### Backend (Node.js + Express)
- Express server with CORS
- Health check endpoint (`/health`)
- Database connection module (if database selected)
- Structured error handling

### Authentication
**Google OAuth + JWT:**
- Passport.js with Google Strategy
- JWT token generation
- Cookie-based token storage
- Protected route middleware

**Google OAuth + SSO:**
- Express session with connect-pg-simple
- Passport session serialization
- Database-backed sessions
- Session-based authentication

### Database (PostgreSQL)
- Docker Compose configuration
- Initial migrations (users table)
- Connection pooling with `pg`
- Migration system

## Troubleshooting

### Port conflicts
- Frontend default: 5173
- Backend default: 5000
- PostgreSQL default: 5432

Change ports in `.env` files if needed.

### Database connection issues
Make sure Docker is running:
```bash
docker ps
```

If PostgreSQL is not running:
```bash
docker-compose up -d
```

### Google OAuth errors
- Verify Client ID and Secret in `.env`
- Check redirect URI matches: `http://localhost:5000/auth/google/callback`
- Enable Google+ API in Google Cloud Console

## Development Commands

### Frontend
- `npm run dev` - Start dev server (port 5173)
- `npm run build` - Build for production
- `npm run preview` - Preview production build

### Backend
- `npm run dev` - Start with hot reload
- `npm start` - Production mode

## Architecture Notes

### Template System
The generator uses a composable template system:
- **base/**: Always included (README, .gitignore)
- **frontend/**: React Vite setup
- **backend/**: Express server
- **auth/**: Authentication (JWT or SSO)
- **db/**: Database configuration

Templates are copied and merged based on your selections.

### Placeholder Replacement
The generator replaces these placeholders:
- `__PROJECT_NAME__` - Your project name
- `__BACKEND_PORT__` - Backend port (5000)
- `__FRONTEND_PORT__` - Frontend port (5173)
- `__AUTH_TYPE__` - Selected auth type
- `__HAS_AUTH__` - true/false
- `__HAS_DATABASE__` - true/false
- `__HAS_BACKEND__` - true/false

## License

MIT



