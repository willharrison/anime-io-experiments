import React, { useState, useEffect, useRef } from 'react';
import './ChatRoom.css';

const SimpleChatRoom = ({ username }) => {
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState('');
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState('');
  
  const socketRef = useRef(null);
  const messagesEndRef = useRef(null);
  
  // Scroll to bottom of messages
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };
  
  // Connect to WebSocket and load chat history
  useEffect(() => {
    console.log('SimpleChatRoom mounted with username:', username);
    
    // Add initial system message
    setMessages([
      {
        type: 'system',
        content: 'Connecting to chat server...',
        timestamp: new Date()
      }
    ]);
    
    // Fetch chat history
    console.log('Fetching chat history from: http://localhost:8080/history');
    fetch('http://localhost:8080/history', {
      method: 'GET',
      headers: {
        'Accept': 'application/json',
      },
      mode: 'cors'
    })
      .then(response => {
        console.log('History response:', response);
        if (!response.ok) {
          throw new Error(`Failed to load chat history: ${response.status}`);
        }
        return response.json();
      })
      .then(data => {
        console.log('Chat history loaded:', data);
        if (Array.isArray(data) && data.length > 0) {
          setMessages(data);
        } else {
          setMessages([{
            type: 'system',
            content: 'No chat history available. Start a conversation!',
            timestamp: new Date()
          }]);
        }
        setTimeout(scrollToBottom, 100);
      })
      .catch(err => {
        console.error('Error loading chat history:', err);
        setMessages([{
          type: 'system',
          content: 'Failed to load chat history. ' + err.message,
          timestamp: new Date()
        }]);
      });
    
    // Connect to WebSocket with explicit URL
    const wsUrl = `ws://localhost:8080/ws?username=${encodeURIComponent(username)}`;
    console.log('Connecting to WebSocket at:', wsUrl);
    
    // Create new WebSocket connection
    socketRef.current = new WebSocket(wsUrl);
    
    socketRef.current.onopen = () => {
      console.log('WebSocket connected successfully');
      setConnected(true);
      setError('');
      
      // Add system message about successful connection
      setMessages(prev => [...prev, {
        type: 'system',
        content: 'Connected to chat server',
        timestamp: new Date()
      }]);
    };
    
    socketRef.current.onmessage = (event) => {
      console.log('WebSocket message received:', event.data);
      try {
        const message = JSON.parse(event.data);
        console.log('Parsed message:', message);
        
        // Filter out duplicate system messages
        setMessages(prev => {
          // For regular messages, always add them
          if (message.type !== 'system') {
            return [...prev, message];
          }
          
          // For system messages, check if we already have a similar one
          const isDuplicate = prev.some(msg => 
            msg.type === 'system' && 
            msg.content === message.content && 
            new Date(msg.timestamp).getTime() > new Date().getTime() - 5000 // Within last 5 seconds
          );
          
          if (isDuplicate) {
            console.log('Filtering out duplicate system message:', message.content);
            return prev;
          } else {
            return [...prev, message];
          }
        });
        
        setTimeout(scrollToBottom, 100);
      } catch (err) {
        console.error('Error parsing WebSocket message:', err);
      }
    };
    
    socketRef.current.onerror = (error) => {
      console.error('WebSocket error:', error);
      setError('Connection error. Please try again later.');
      setConnected(false);
    };
    
    socketRef.current.onclose = () => {
      console.log('WebSocket connection closed');
      setConnected(false);
      setError('Connection lost. Please refresh the page to reconnect.');
    };
    
    // Clean up on unmount
    return () => {
      console.log('Component unmounting, closing WebSocket connection');
      if (socketRef.current) {
        socketRef.current.close();
      }
    };
  }, [username]);
  
  // Send a new message
  const sendMessage = (e) => {
    e.preventDefault();
    
    if (!newMessage.trim() || !connected) {
      return;
    }
    
    const messageObj = {
      content: newMessage.trim()
    };
    
    console.log('Sending message:', messageObj);
    
    try {
      socketRef.current.send(JSON.stringify(messageObj));
      setNewMessage('');
    } catch (err) {
      console.error('Error sending message:', err);
      setError('Failed to send message. Please try again.');
    }
  };
  
  // Format timestamp
  const formatTime = (timestamp) => {
    try {
      const date = new Date(timestamp);
      return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    } catch (err) {
      return '??:??';
    }
  };
  
  return (
    <div className="chat-room">
      <div className="chat-status">
        <span className={`status-indicator ${connected ? 'connected' : 'disconnected'}`}></span>
        <span className="status-text">
          {connected ? 'Connected' : 'Disconnected'}
        </span>
        {error && <span className="error-text">{error}</span>}
      </div>
      
      <div className="messages-container">
        {messages.length === 0 ? (
          <div className="no-messages">
            <p>Loading messages...</p>
          </div>
        ) : (
          messages.map((msg, index) => (
            <div 
              key={index} 
              className={`message ${msg.type === 'system' ? 'system-message' : 
                (msg.username === username ? 'own-message' : 'other-message')}`}
            >
              {msg.type !== 'system' && (
                <div className="message-header">
                  <span className="message-username">{msg.username}</span>
                  <span className="message-time">{formatTime(msg.timestamp)}</span>
                </div>
              )}
              <div className="message-content">{msg.content}</div>
            </div>
          ))
        )}
        <div ref={messagesEndRef} />
      </div>
      
      <form className="message-form" onSubmit={sendMessage}>
        <input
          type="text"
          value={newMessage}
          onChange={(e) => setNewMessage(e.target.value)}
          placeholder="Type a message..."
          disabled={!connected}
        />
        <button 
          type="submit" 
          disabled={!connected || !newMessage.trim()}
        >
          Send
        </button>
      </form>
    </div>
  );
};

export default SimpleChatRoom;
