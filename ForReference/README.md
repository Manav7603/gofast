# create-boiler-plate v2.0

A production-ready CLI tool for generating full-stack boilerplate projects with **TypeScript support**.

## Usage

```bash
npx create-boiler-plate
```

## ✨ What's New in v2

- **TypeScript Support**: Choose between JavaScript or TypeScript for your entire stack
- **More Frameworks**: Next.js, Angular, NestJS, Fastify support
- **Additional Auth**: GitHub OAuth, Email + Password authentication
- **More Databases**: MySQL, MongoDB support
- **100% Backward Compatible**: v1 projects work identically

## Features

- **Interactive CLI**: User-friendly prompts to configure your project
- **Language Choice**: JavaScript or TypeScript
- **Composable Templates**: Modular architecture for easy customization
- **Multiple Stacks**: Support for various frontend, backend, and database configurations
- **Authentication Ready**: Multiple auth providers (Google, GitHub, Email+Password)
- **Docker Integration**: Database containers with Docker Compose

## Supported Configurations

### Frontend
- **React with Vite** (JavaScript | TypeScript) ✅ Full
- **Next.js** (JavaScript | TypeScript) ✅ Basic
- **Angular** (TypeScript only) ⚠️ Placeholder

### Backend
- **Node.js with Express** (JavaScript | TypeScript) ✅ Full
- **Node.js with Fastify** (JavaScript | TypeScript) ✅ Basic
- **Node.js with NestJS** (TypeScript only) ⚠️ Placeholder

### Authentication
- **Google OAuth** (JWT | SSO) ✅ Full
- **GitHub OAuth** ✅ Basic
- **Email + Password** ✅ Basic

### Database
- **PostgreSQL** (Docker) ✅ Full
- **MySQL** (Docker) ✅ Basic
- **MongoDB** (Docker) ✅ Basic

## Project Structure

Generated projects follow this structure:

```
my-app/
├── frontend/           # React frontend
│   ├── src/
│   ├── package.json
│   └── vite.config.js
├── backend/            # Express backend
│   ├── server.js
│   ├── auth.js         # Auth routes (if enabled)
│   ├── db.js           # Database connection
│   └── package.json
├── docker-compose.yml  # Database services (if enabled)
├── migrations/         # Database migrations (if enabled)
├── .gitignore
└── README.md
```

## Development

### Installation

```bash
npm install
```

### Local Testing

```bash
npm link
create-boiler-plate
```

### Project Requirements

- Node.js >= 18.0.0
- Docker (if using database features)

## Template Architecture

The generator uses a composable template system:

```
templates/
├── base/               # Always included
├── frontend/           # Frontend frameworks
├── backend/            # Backend frameworks
├── auth/               # Authentication methods
└── db/                 # Database configurations
```

Each template is independent and can be composed together based on user selections.

## License

MIT



