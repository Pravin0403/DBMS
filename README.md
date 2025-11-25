# Task Manager - Go + PostgreSQL + React + Firebase

A full-stack task management application with authentication and CRUD operations.

## Tech Stack

- **Backend**: Go (Gin framework) + PostgreSQL
- **Frontend**: React
- **Authentication**: Firebase

## Project Structure

```
task-manager/
├── backend/          # Go backend server
│   ├── main.go       # Entry point
│   ├── config/       # Configuration
│   ├── models/       # Database models
│   ├── controllers/  # API controllers
│   ├── routes/       # API routes
│   └── utils/        # Utilities
├── frontend/         # React application
│   ├── src/
│   │   ├── components/  # React components
│   │   ├── api/         # API integration
│   │   └── firebase/     # Firebase config
│   └── public/
├── db/              # Database scripts
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.20+
- PostgreSQL 14+
- Node.js 18+
- Firebase account

### Installation

1. **Clone the repository** (or navigate to your project directory)

2. **Set up the Backend**:
   ```bash
   cd backend
   go mod download
   ```
   
   See [backend/SETUP.md](backend/SETUP.md) for detailed backend setup instructions.

3. **Set up the Frontend**:
   ```bash
   cd ../frontend
   npm install
   ```
   
   See [frontend/SETUP.md](frontend/SETUP.md) for detailed frontend setup instructions.

4. **Configure environment variables**:
   - Backend: Create a `.env` file in the `backend/` directory with your database credentials
   - Frontend: Update `src/firebase/firebase.js` with your Firebase configuration

5. **Start the servers**:
   - Backend: `cd backend && go run main.go` (runs on port 8080)
   - Frontend: `cd frontend && npm start` (runs on port 3000)

### Database Schema

```sql
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## API Endpoints

- `GET /tasks` - Get all tasks for authenticated user
- `POST /tasks` - Create a new task
- `PUT /tasks/:id` - Update a task
- `DELETE /tasks/:id` - Delete a task

## Features

- User authentication with Firebase
- Create, read, update, delete tasks
- Task status management (pending/done)
- User-specific task isolation
- Modern React UI
- RESTful API with Go

## License

MIT
