# Project Overview

## 📋 Task Manager Application

A full-stack task management application built with modern technologies to demonstrate CRUD operations, authentication, and database integration.

## 🏗️ Architecture

### Backend (Go + PostgreSQL)
- **Framework**: Gin (HTTP web framework)
- **Database**: PostgreSQL
- **ORM**: Native SQL with `database/sql` driver
- **Port**: 8080

**Key Files**:
- `backend/main.go` - Server entry point
- `backend/config/config.go` - Configuration management
- `backend/models/task.go` - Database models and operations
- `backend/controllers/task_controller.go` - Business logic
- `backend/routes/routes.go` - API route handlers

### Frontend (React)
- **Framework**: React 18
- **HTTP Client**: Axios
- **Authentication**: Firebase SDK
- **Port**: 3000

**Key Files**:
- `frontend/src/App.js` - Main app component with routing
- `frontend/src/components/Login.js` - Authentication UI
- `frontend/src/components/TaskList.js` - Task management UI
- `frontend/src/components/TaskItem.js` - Individual task card
- `frontend/src/components/TaskForm.js` - Create/edit task form
- `frontend/src/api/api.js` - API integration layer
- `frontend/src/firebase/firebase.js` - Firebase configuration

## 🔑 Features

### Authentication
- Email/Password sign up and login
- Google Sign-In
- Firebase Authentication integration
- User-specific task isolation

### Task Management
- ✅ Create new tasks
- 📖 View all tasks (pending and completed)
- ✏️ Edit existing tasks
- 🗑️ Delete tasks
- ☑️ Mark tasks as done/pending

### Data Structure
```sql
tasks table:
├── id (serial, primary key)
├── user_id (text, indexed)
├── title (varchar(255), required)
├── description (text, optional)
├── status (varchar(50), default: 'pending')
├── created_at (timestamp)
└── updated_at (timestamp)
```

## 📡 API Endpoints

| Method | Endpoint | Description | Headers Required |
|--------|----------|-------------|------------------|
| GET | `/api/v1/tasks` | Get all tasks | `X-User-ID` |
| GET | `/api/v1/tasks/:id` | Get single task | `X-User-ID` |
| POST | `/api/v1/tasks` | Create task | `X-User-ID` |
| PUT | `/api/v1/tasks/:id` | Update task | `X-User-ID` |
| DELETE | `/api/v1/tasks/:id` | Delete task | `X-User-ID` |

## 🎨 UI Features

- **Modern Design**: Gradient backgrounds, card-based layout
- **Responsive**: Works on mobile and desktop
- **Task Status**: Visual distinction between pending and completed
- **Real-time Updates**: Automatic refresh after operations
- **Form Validation**: Required fields and error handling

## 🔐 Security

- Firebase handles authentication securely
- User ID passed in headers (X-User-ID)
- Database-level user isolation
- CORS configured for cross-origin requests

## 📦 Dependencies

### Backend
- github.com/gin-gonic/gin - Web framework
- github.com/lib/pq - PostgreSQL driver
- github.com/joho/godotenv - Environment variables
- github.com/gin-contrib/cors - CORS middleware

### Frontend
- react & react-dom - UI framework
- axios - HTTP client
- firebase - Authentication
- react-router-dom - Routing

## 🚀 Deployment Considerations

### Backend
1. Set environment variables in production
2. Use connection pooling for database
3. Add authentication middleware
4. Implement rate limiting
5. Add logging and monitoring

### Frontend
1. Update API_URL in `src/api/api.js` for production
2. Configure Firebase for production domain
3. Add error boundaries
4. Implement service worker for offline support
5. Optimize bundle size

### Database
1. Set up proper backups
2. Add indexes for performance
3. Implement soft deletes if needed
4. Add database migrations
5. Monitor query performance

## 🎯 Future Enhancements

- [ ] Task categories/tags
- [ ] Due dates and reminders
- [ ] Task priorities
- [ ] Search and filter functionality
- [ ] File attachments
- [ ] Task sharing
- [ ] Dark mode
- [ ] Mobile app version
- [ ] Real-time collaboration
- [ ] Analytics and insights

## 📝 Development Workflow

1. **Backend Development**:
   ```bash
   cd backend
   go run main.go
   # Test with: curl http://localhost:8080/health
   ```

2. **Frontend Development**:
   ```bash
   cd frontend
   npm start
   # Opens at http://localhost:3000
   ```

3. **Database Changes**:
   ```bash
   psql -U postgres -d taskmanager -f db/init.sql
   ```

## 📚 Learning Objectives Met

✅ RESTful API design  
✅ CRUD operations  
✅ User authentication  
✅ Database integration  
✅ Frontend-backend communication  
✅ Modern web development practices  
✅ Security considerations  
✅ Scalable architecture  
✅ Error handling  
✅ User experience design  

## 🤝 Contributing

This is a learning project. Feel free to fork and enhance!

## 📄 License

MIT License - Feel free to use this project for learning purposes.

