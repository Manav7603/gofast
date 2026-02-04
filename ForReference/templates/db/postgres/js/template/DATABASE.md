# PostgreSQL Database

This directory contains the PostgreSQL database configuration and migrations.

## Setup

1. Start the database:
   ```bash
   docker-compose up -d
   ```

2. The database will be available at:
   - Host: localhost
   - Port: 5432
   - Database: __PROJECT_NAME__
   - User: postgres
   - Password: postgres

3. Migrations in the `migrations/` directory will run automatically on first startup.

## Connection String

```
postgresql://postgres:postgres@localhost:5432/__PROJECT_NAME__
```

## Management

View logs:
```bash
docker-compose logs -f postgres
```

Stop database:
```bash
docker-compose down
```

Stop and remove data:
```bash
docker-compose down -v
```

## Adding Migrations

Create a new SQL file in the `migrations/` directory with a sequential number prefix:
```
migrations/
  001_users.sql
  002_posts.sql
  003_comments.sql
```

Note: Migrations only run automatically on initial database creation. For existing databases, run migrations manually.



