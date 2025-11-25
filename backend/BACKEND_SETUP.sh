#!/bin/bash
# Backend Setup Script for Task Manager

echo "🚀 Setting up Task Manager Backend..."
echo ""

# Step 1: Download dependencies
echo "📦 Step 1: Downloading Go dependencies..."
go mod download
if [ $? -eq 0 ]; then
    echo "✅ Dependencies downloaded successfully"
else
    echo "❌ Failed to download dependencies"
    exit 1
fi

echo ""
echo "📝 Step 2: Create a .env file with your PostgreSQL credentials"
echo "Example content for .env file:"
echo "DB_HOST=localhost"
echo "DB_PORT=5432"
echo "DB_USER=postgres"
echo "DB_PASSWORD=your_password_here"
echo "DB_NAME=taskmanager"
echo "PORT=8080"
echo ""
read -p "Press Enter after you've created the .env file..."

# Step 3: Check PostgreSQL connection
echo ""
echo "🔍 Testing PostgreSQL connection..."
if psql -U postgres -d taskmanager -c "SELECT 1;" > /dev/null 2>&1; then
    echo "✅ Database connection successful"
else
    echo "⚠️  Could not connect to database. Make sure:"
    echo "   1. PostgreSQL is running"
    echo "   2. Database 'taskmanager' exists"
    echo "   3. Credentials in .env are correct"
fi

echo ""
echo "✨ Setup complete! Now run: go run main.go"
echo ""
