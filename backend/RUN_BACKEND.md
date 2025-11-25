# How to Run the Backend - Step by Step

## ⚠️ Current Issue
**PostgreSQL is not running.** You need to start it first.

---

## 📋 Complete Procedure

### Step 1: Start PostgreSQL

**Option A: Using Services (Recommended)**
```powershell
# Start PostgreSQL service
net start postgresql-x64-16

# If that doesn't work, try:
net start postgresql-x64-15
# or
net start postgresql-x64-14
```

**Option B: Using Task Manager**
1. Press `Ctrl + Shift + Esc` to open Task Manager
2. Go to "Services" tab
3. Look for "postgresql" service
4. Right-click → "Start"

**Option C: Check if already running**
```powershell
Get-Service -Name postgresql*
```

---

### Step 2: Create the Database

Once PostgreSQL is running, create the database:

```powershell
# Navigate to the project root
cd C:\Intern_Projects\DBMS

# Create the database
createdb -U postgres taskmanager

# If createdb doesn't work, use psql:
psql -U postgres
# Then in psql prompt:
CREATE DATABASE taskmanager;
\q
```

Then initialize the schema:
```powershell
psql -U postgres -d taskmanager -f db\init.sql
```

---

### Step 3: Configure Environment

The `.env` file is already created. You may need to update it with your PostgreSQL password:

```powershell
# Edit .env file (use Notepad or any editor)
notepad backend\.env
```

Make sure the password matches your PostgreSQL password.

---

### Step 4: Run the Backend

Open PowerShell in the backend folder and run:

```powershell
# Navigate to backend folder
cd C:\Intern_Projects\DBMS\backend

# Add Go to PATH (if not already there)
$env:PATH += ";C:\Program Files\Go\bin"

# Run the backend
go run main.go
```

**Expected Output:**
```
✅ Connected to PostgreSQL
🚀 Server starting on port 8080
```

---

### Step 5: Test the Backend

Open a **NEW** PowerShell window and run:

```powershell
curl http://localhost:8080/health
```

You should see:
```json
{
  "status": "OK",
  "message": "Server is running"
}
```

---

## 🎯 Quick Commands Reference

```powershell
# 1. Start PostgreSQL
net start postgresql-x64-16

# 2. Navigate to backend
cd C:\Intern_Projects\DBMS\backend

# 3. Add Go to PATH (one-time per session)
$env:PATH += ";C:\Program Files\Go\bin"

# 4. Run backend
go run main.go
```

---

## ❌ Common Errors

### Error: "No connection could be made"
- **Solution**: Start PostgreSQL service first
- Command: `net start postgresql-x64-16`

### Error: "database does not exist"
- **Solution**: Create the database
- Command: `createdb -U postgres taskmanager`

### Error: "password authentication failed"
- **Solution**: Update password in `.env` file
- Edit: `backend/.env`

### Error: "go: command not found"
- **Solution**: Add Go to PATH
- Command: `$env:PATH += ";C:\Program Files\Go\bin"`

---

## 🔄 After Making Changes

When you make code changes, stop the server (Ctrl+C) and run `go run main.go` again.

The server auto-reloads on code changes (with the `air` tool if installed).

---

## 🚀 Keep Backend Running

- Keep the PowerShell window open
- Don't close it while using the app
- Open a new terminal for other commands

