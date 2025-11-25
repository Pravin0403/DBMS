# Backend Setup Instructions

## Prerequisites

- Go 1.20 or higher
- PostgreSQL 14 or higher
- Git

## Step 1: Install Dependencies

```bash
cd backend
go mod download
```

## Step 2: Set Up PostgreSQL

1. Create a PostgreSQL database:
```bash
createdb taskmanager
```

Or using psql:
```sql
CREATE DATABASE taskmanager;
```

2. Run the initialization script:
```bash
psql -U postgres -d taskmanager -f ../db/init.sql
```

## Step 3: Configure Environment Variables

Create a `.env` file in the backend directory:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=taskmanager
PORT=8080
```

Replace `your_password` with your PostgreSQL password.

## Step 4: Run the Server

```bash
go run main.go
```

The API will be available at `http://localhost:8080`

## Test the API

You can test the health endpoint:
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "OK",
  "message": "Server is running"
}
```

## API Endpoints

- `GET /api/v1/tasks` - Get all tasks (requires X-User-ID header)
- `GET /api/v1/tasks/:id` - Get a single task
- `POST /api/v1/tasks` - Create a new task
- `PUT /api/v1/tasks/:id` - Update a task
- `DELETE /api/v1/tasks/:id` - Delete a task

All endpoints require the `X-User-ID` header with the Firebase user ID.
