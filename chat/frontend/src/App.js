import React, { useState, useEffect } from 'react';
import './App.css';
import LoginForm from './components/LoginForm';
import DiscordChatRoom from './components/DiscordChatRoom';

function App() {
  const [username, setUsername] = useState('');
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  
  // Check if user was previously logged in
  useEffect(() => {
    const savedUsername = localStorage.getItem('chatUsername');
    if (savedUsername) {
      setUsername(savedUsername);
      setIsLoggedIn(true);
    }
  }, []);
  
  const handleLogout = () => {
    // Close WebSocket connection if it exists
    // The WebSocket connection is managed in the DiscordChatRoom component
    
    // Clear username from localStorage
    localStorage.removeItem('chatUsername');
    
    // Reset state
    setUsername('');
    setIsLoggedIn(false);
  };

  const handleLogin = async (username) => {
    const handleServerUsername = (serverUsername) => {
      // The actual username might be modified by the server (with #2, #3, etc.)
      // We'll set it initially, but it might be updated when the connection is established
      setUsername(serverUsername);
      localStorage.setItem('chatUsername', serverUsername);
    };
    handleServerUsername(username);
    setIsLoggedIn(true);
    return null; // No error
  };
  
  // Handle username changes from the server (when a suffix is added)
  const handleUsernameChange = (newUsername) => {
    console.log(`Username updated from server: ${username} -> ${newUsername}`);
    setUsername(newUsername);
    localStorage.setItem('chatUsername', newUsername);
  };
  
  return (
    <div className="App">
      <header className="App-header">
        <h1>Real-time Chat App</h1>
        {isLoggedIn && (
          <button className="logout-button" onClick={handleLogout}>
            Logout
          </button>
        )}
      </header>
      
      <main>
        {isLoggedIn ? (
          <DiscordChatRoom 
            username={username} 
            onLogout={handleLogout} 
            onUsernameChange={handleUsernameChange}
          />
        ) : (
          <LoginForm onLogin={handleLogin} />
        )}
      </main>
      
      <footer>
        <p>&copy; {new Date().getFullYear()} Real-time Chat App</p>
      </footer>
      <!-- 100% privacy-first analytics -->
      <script async src="https://scripts.simpleanalyticscdn.com/latest.js"></script>
    </div>
  );
}

export default App;
