# Backend Running Instructions

## 📍 Quick Steps (Do these in the `backend` folder)

### Step 1: Install Dependencies
```bash
cd backend
go mod download
```

### Step 2: Create `.env` File
Create a file named `.env` in the `backend` folder with this content:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password
DB_NAME=taskmanager
PORT=8080
```

**Important**: Replace `your_postgres_password` with your actual PostgreSQL password!

### Step 3: Run the Server
```bash
go run main.go
```

You should see:
```
✅ Connected to PostgreSQL
🚀 Server starting on port 8080
```

## 🧪 Test if it's Working

Open a new terminal and run:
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

## ⚠️ Troubleshooting

### Error: "No .env file found"
- Create a `.env` file in the `backend` folder
- Copy the content from above

### Error: "Could not connect to database"
1. Check PostgreSQL is running:
   ```bash
   # Windows
   net start postgresql-x64-14
   
   # Linux/Mac
   sudo systemctl start postgresql
   ```
2. Check your database exists:
   ```bash
   psql -U postgres -l
   ```
3. Verify credentials in `.env` file

### Error: "module not found"
Run:
```bash
go mod tidy
go mod download
```

### Error: "no such host"
- Make sure PostgreSQL is installed and running
- Verify DB_HOST in `.env` is correct (usually `localhost`)

## 🎯 What Happens When It Runs?

The backend server will:
1. ✅ Load configuration from `.env`
2. ✅ Connect to PostgreSQL database
3. ✅ Start HTTP server on port 8080
4. ✅ Provide API endpoints for tasks CRUD

## 📝 Notes

- Keep this terminal window open while the backend is running
- The server will reload when you restart it
- Check terminal for any error messages
- Default port is 8080 (change in `.env` if needed)

## 🔗 Next Steps

Once backend is running, start the frontend in another terminal:
```bash
cd frontend
npm install
npm start
```
