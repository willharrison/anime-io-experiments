import React, { useState } from 'react';
import './LoginForm.css';

const LoginForm = ({ onLogin }) => {
  const [username, setUsername] = useState('');
  const [error, setError] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();
    
    // Validate username
    const trimmedUsername = username.trim();
    if (!trimmedUsername) {
      setError('Please enter your name');
      return;
    }
    
    if (trimmedUsername.length < 3) {
      setError('Name must be at least 3 characters');
      return;
    }
    
    if (trimmedUsername.length > 20) {
      setError('Name must be less than 20 characters');
      return;
    }
    
    // Clear error and call login handler
    setError('');
    onLogin(trimmedUsername);
  };

  return (
    <div className="login-container">
      <div className="login-form-wrapper">
        <h2>Join the Chat</h2>
        <p>Enter your name to start chatting</p>
        
        <form className="login-form" onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="username">Your Name</label>
            <input
              type="text"
              id="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="Enter your name"
              autoFocus
            />
            {error && <div className="error-message">{error}</div>}
          </div>
          
          <button type="submit" className="login-button">
            Join Chat
          </button>
        </form>
      </div>
    </div>
  );
};

export default LoginForm;
