# Complete Setup Guide for Task Manager Backend

## What You Need Installed

✅ **Go** - Already installed (v1.25.3)
❌ **PostgreSQL** - NOT installed (you need to install it)

---

## Installation Steps

### 1. Install PostgreSQL

**Download from**: https://www.postgresql.org/download/windows/

**Steps**:
1. Click "Download" button for PostgreSQL
2. Run the installer (`.exe` file)
3. During installation, remember the password you set for `postgres` user
4. Complete the installation
5. **Add PostgreSQL bin to PATH**:
   - Go to: Control Panel → System → Environment Variables
   - Add to PATH: `C:\Program Files\PostgreSQL\16\bin` (version may vary)

---

### 2. Verify Installation

Open PowerShell and check:

```powershell
# Check PostgreSQL version
psql --version

# Check if service is running
Get-Service postgresql*
```

---

### 3. Create the Database

```powershell
# Navigate to project
cd C:\Intern_Projects\DBMS

# Create database
createdb -U postgres taskmanager

# Or use psql
psql -U postgres
# Then run: CREATE DATABASE taskmanager;
# Exit with: \q
```

---

### 4. Initialize Database Schema

```powershell
# From the project root
psql -U postgres -d taskmanager -f db\init.sql
```

---

### 5. Configure Backend

Update `backend/.env` with your PostgreSQL password:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=YOUR_POSTGRES_PASSWORD
DB_NAME=taskmanager
PORT=8080
```

---

### 6. Run the Backend

```powershell
# Navigate to backend
cd backend

# Add Go to PATH (if needed)
$env:PATH += ";C:\Program Files\Go\bin"

# Run
go run main.go
```

**OR use the script**:
```powershell
.\start.ps1
```

Expected output:
```
✅ Connected to PostgreSQL
🚀 Server starting on port 8080
```

---

### 7. Test It

Open a new PowerShell window:

```powershell
curl http://localhost:8080/health
```

Should return:
```json
{
  "status": "OK",
  "message": "Server is running"
}
```

---

## Troubleshooting

### PostgreSQL not starting
```powershell
# Check service status
Get-Service postgresql*

# Start the service
net start postgresql-x64-16
```

### "createdb: command not found"
Add PostgreSQL to PATH:
```powershell
$env:PATH += ";C:\Program Files\PostgreSQL\16\bin"
```

### "password authentication failed"
- Check password in `backend/.env`
- Reset PostgreSQL password if needed

### Connection refused error
- PostgreSQL service not running
- Run: `net start postgresql-x64-16`

---

## Quick Commands Reference

```powershell
# Start PostgreSQL
net start postgresql-x64-16

# Stop PostgreSQL
net stop postgresql-x64-16

# Check if running
Get-Service postgresql*

# Create database
createdb -U postgres taskmanager

# Connect to database
psql -U postgres -d taskmanager

# Initialize schema
psql -U postgres -d taskmanager -f db\init.sql

# Run backend
cd C:\Intern_Projects\DBMS\backend
$env:PATH += ";C:\Program Files\Go\bin"
go run main.go
```

---

## Current Status

✅ Go installed (v1.25.3)
✅ Code ready
✅ .env file created
❌ PostgreSQL not installed
❌ Database not created

**Next Step**: Install PostgreSQL from https://www.postgresql.org/download/windows/


