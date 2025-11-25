// Firebase Configuration
// IMPORTANT: Replace these values with your Firebase project credentials
// Get them from: https://console.firebase.google.com/

import { initializeApp } from 'firebase/app';
import { getAuth, GoogleAuthProvider } from 'firebase/auth';

// TODO: Replace with your Firebase config
const firebaseConfig = {
 apiKey: "AIzaSyDYNukfiAEy8e3N0e8cbIpqUsYqPHYoXP4",
  authDomain: "dbms-22c1c.firebaseapp.com",
  projectId: "dbms-22c1c",
  storageBucket: "dbms-22c1c.firebasestorage.app",
  messagingSenderId: "899475380275",
  appId: "1:899475380275:web:63a17d6a669c40e5d62b46",
  measurementId: "G-6VWTPJSRJT"
};

// Initialize Firebase
const app = initializeApp(firebaseConfig);

// Initialize Firebase Authentication and get a reference to the service
export const auth = getAuth(app);
export const googleProvider = new GoogleAuthProvider();

export default app;
