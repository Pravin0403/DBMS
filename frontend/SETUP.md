# Frontend Setup Instructions

## Prerequisites

- Node.js 18 or higher
- npm or yarn
- Firebase account

## Step 1: Install Dependencies

```bash
cd frontend
npm install
```

## Step 2: Configure Firebase

1. Create a Firebase project:
   - Go to https://console.firebase.google.com
   - Click "Add Project" and follow the instructions

2. Enable Authentication:
   - In your Firebase project, go to "Authentication"
   - Click "Get Started"
   - Enable "Email/Password" authentication
   - (Optional) Enable "Google" authentication

3. Get your Firebase configuration:
   - Go to Project Settings (gear icon) > General
   - Scroll down to "Your apps" section
   - Click on the web icon (</>)
   - Copy the Firebase configuration object

4. Update `src/firebase/firebase.js`:
   Replace the placeholder values with your actual Firebase config:
   ```javascript
   const firebaseConfig = {
     apiKey: "YOUR_ACTUAL_API_KEY",
     authDomain: "YOUR_ACTUAL_AUTH_DOMAIN",
     projectId: "YOUR_ACTUAL_PROJECT_ID",
     storageBucket: "YOUR_ACTUAL_STORAGE_BUCKET",
     messagingSenderId: "YOUR_ACTUAL_MESSAGING_SENDER_ID",
     appId: "YOUR_ACTUAL_APP_ID"
   };
   ```

## Step 3: Start the Development Server

```bash
npm start
```

The app will open at `http://localhost:3000`

## Build for Production

```bash
npm run build
```

This creates an optimized production build in the `build` folder.

## Troubleshooting

### Firebase Configuration
Make sure you've added your domain to Firebase Authentication settings if you plan to deploy.

### CORS Issues
Ensure the backend is running on port 8080 and CORS is configured to allow requests from `http://localhost:3000`

### API Connection
Check that the backend is running and accessible at `http://localhost:8080`

