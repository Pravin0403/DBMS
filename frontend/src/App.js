import React, { useState, useEffect } from 'react';
import Login from './components/Login';
import TaskList from './components/TaskList';
import EventsList from './components/EventsList';
import { auth } from './firebase/firebase';
import { onAuthStateChanged } from 'firebase/auth';

function App() {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [view, setView] = useState('tasks');

  useEffect(() => {
    const unsubscribe = onAuthStateChanged(auth, (user) => {
      setUser(user);
      setLoading(false);
    });

    return () => unsubscribe();
  }, []);

  if (loading) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '100vh',
        color: 'white'
      }}>
        <h2>Loading...</h2>
      </div>
    );
  }

  if (!user) {
    return <Login />;
  }

  return (
    <div className="App">
      <div style={{ display: 'flex', gap: 12, padding: 16 }}>
        <button onClick={() => setView('tasks')} style={{ padding: '8px 12px', background: view === 'tasks' ? '#444' : '#222', color: 'white', borderRadius: 6 }}>Tasks</button>
        <button onClick={() => setView('events')} style={{ padding: '8px 12px', background: view === 'events' ? '#444' : '#222', color: 'white', borderRadius: 6 }}>Events</button>
      </div>
      {view === 'tasks' ? (
        <TaskList user={user} />
      ) : (
        <EventsList user={user} />
      )}
    </div>
  );
}

export default App;
