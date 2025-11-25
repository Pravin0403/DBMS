# Quick Start Guide

This guide will help you get the Task Manager up and running in minutes.

## Step 1: Database Setup

### Option A: Using psql

```bash
# Create the database
createdb taskmanager

# Run the schema
psql -U postgres -d taskmanager -f db/init.sql
```

### Option B: Using pgAdmin or other GUI

1. Create a database named `taskmanager`
2. Run the SQL script in `db/init.sql`

## Step 2: Backend Setup

1. **Navigate to backend directory**:
   ```bash
   cd backend
   ```

2. **Create `.env` file**:
   ```bash
   # Copy the example
   cp .env.example .env
   ```
   
   Then edit `.env` with your PostgreSQL credentials:
   ```
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password_here
   DB_NAME=taskmanager
   PORT=8080
   ```

3. **Install dependencies and run**:
   ```bash
   go mod download
   go run main.go
   ```

   You should see:
   ```
   ✅ Connected to PostgreSQL
   🚀 Server starting on port 8080
   ```

## Step 3: Frontend Setup

1. **Navigate to frontend directory**:
   ```bash
   cd frontend
   ```

2. **Install dependencies**:
   ```bash
   npm install
   ```

3. **Configure Firebase**:
   - Create a Firebase project at https://console.firebase.google.com
   - Enable Email/Password authentication
   - Get your config from Project Settings > General
   - Update `src/firebase/firebase.js` with your config

4. **Run the app**:
   ```bash
   npm start
   ```

   The app will open at http://localhost:3000

## Step 4: Test the Application

1. Sign up or log in with Firebase
2. Create a new task
3. Mark it as done
4. Edit and delete tasks

## Troubleshooting

### Database Connection Issues
- Check PostgreSQL is running: `pg_isready`
- Verify credentials in `.env`
- Ensure database exists: `psql -l | grep taskmanager`

### Firebase Authentication Issues
- Double-check your Firebase config
- Make sure Email/Password auth is enabled
- Check browser console for errors

### CORS Issues
- Ensure backend is running on port 8080
- Check CORS headers in `backend/routes/routes.go`
- Verify frontend is on port 3000

### Module Errors (Go)
```bash
cd backend
go mod tidy
go mod download
```

### Module Errors (npm)
```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
```

## Next Steps

- Customize the UI in `frontend/src/components/`
- Add more features to backend API in `backend/controllers/`
- Deploy to production (see README.md)

## Need Help?

- Check the detailed setup guides:
  - Backend: [backend/SETUP.md](backend/SETUP.md)
  - Frontend: [frontend/SETUP.md](frontend/SETUP.md)
- Review the API endpoints in README.md
