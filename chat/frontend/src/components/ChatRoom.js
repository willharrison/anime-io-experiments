import React, { useState, useEffect, useRef } from 'react';
import './ChatRoom.css';

const ChatRoom = ({ username }) => {
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState('');
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  
  const socketRef = useRef(null);
  const messagesEndRef = useRef(null);
  
  // Scroll to bottom of messages
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };
  
  // Connect to WebSocket and load chat history
  useEffect(() => {
    // Reset state when component mounts
    setMessages([]);
    setConnected(false);
    setError('');
    setIsLoading(true);
    // Fetch chat history
    setIsLoading(true);
    // Use the same host as the WebSocket connection
    const apiHost = 'http://localhost:8080';
    console.log('Fetching chat history from:', `${apiHost}/history`);
    
    // First create a test message to ensure the UI works
    const testMessage = {
      type: 'system',
      content: 'Loading chat history...',
      timestamp: new Date()
    };
    setMessages([testMessage]);
    
    fetch(`${apiHost}/history`, {
      method: 'GET',
      headers: {
        'Accept': 'application/json',
      },
      mode: 'cors',
      credentials: 'omit'
    })
      .then(response => {
        if (!response.ok) {
          throw new Error(`Failed to load chat history: ${response.status} ${response.statusText}`);
        }
        console.log('History response received:', response);
        return response.json();
      })
      .then(data => {
        console.log('Chat history loaded:', data);
        setMessages(data || []);
        setTimeout(scrollToBottom, 100);
      })
      .catch(err => {
        console.error('Error loading chat history:', err);
        setError('Failed to load chat history. Please try again later.');
        setMessages([]);
      })
      .finally(() => {
        setIsLoading(false);
      });
    
    // Connect to WebSocket with explicit protocol and host
    const wsUrl = `ws://localhost:8080/ws?username=${encodeURIComponent(username)}`;
    console.log('Connecting to WebSocket URL:', wsUrl);
    
    // Close any existing connection
    if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
      console.log('Closing existing WebSocket connection');
      socketRef.current.close();
    }
    
    socketRef.current = new WebSocket(wsUrl);
    
    socketRef.current.onopen = () => {
      console.log('WebSocket connected');
      setConnected(true);
      setError('');
    };
    
    socketRef.current.onmessage = (event) => {
      console.log('WebSocket message received:', event.data);
      try {
        const message = JSON.parse(event.data);
        console.log('Parsed message:', message);
        
        // Check if this is a duplicate message (by comparing content and timestamp if available)
        setMessages(prevMessages => {
          const messages = prevMessages || [];
          
          // For system messages about users joining/leaving, always add them
          if (message.type === 'system') {
            return [...messages, message];
          }
          
          // For regular messages, check if we already have a temporary version
          const isDuplicate = messages.some(msg => 
            msg.isTemp && 
            msg.username === message.username && 
            msg.content === message.content
          );
          
          if (isDuplicate) {
            // Replace the temporary message with the real one
            return messages.map(msg => 
              (msg.isTemp && msg.username === message.username && msg.content === message.content) 
                ? message 
                : msg
            );
          } else {
            // Add as a new message
            return [...messages, message];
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
      console.log('WebSocket disconnected');
      setConnected(false);
      
      // Try to reconnect after a delay
      setTimeout(() => {
        if (socketRef.current?.readyState === WebSocket.CLOSED) {
          setError('Connection lost. Attempting to reconnect...');
          // The component will unmount and remount to trigger a reconnection
        }
      }, 3000);
    };
    
    // Clean up on unmount
    return () => {
      console.log('Component unmounting, closing WebSocket connection');
      if (socketRef.current) {
        socketRef.current.close();
        socketRef.current = null;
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
    
    try {
      console.log('Sending message:', messageObj);
      socketRef.current.send(JSON.stringify(messageObj));
      
      // Add the message to the UI immediately for better UX
      // This will be replaced by the server's response if successful
      const tempMessage = {
        type: 'message',
        username: username,
        content: newMessage.trim(),
        timestamp: new Date(),
        isTemp: true // Mark as temporary so we can replace it later if needed
      };
      
      setMessages(prevMessages => [...(prevMessages || []), tempMessage]);
      setNewMessage('');
      setTimeout(scrollToBottom, 100);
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
      console.error('Error formatting timestamp:', err);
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
        {isLoading ? (
          <div className="no-messages">
            <p>Loading messages...</p>
          </div>
        ) : messages && messages.length === 0 ? (
          <div className="no-messages">
            <p>No messages yet. Be the first to say hello!</p>
          </div>
        ) : (
          messages && messages.map((msg, index) => (
            <div 
              key={index} 
              className={`message ${msg.type === 'system' ? 'system-message' : 
                (msg.username === username ? 'own-message' : 'other-message')}`}
            >
              {msg.type !== 'system' && (
                <div className="message-header">
                  <span className="message-username">{msg.username}</span>
                  <span className="message-time">{formatTime(msg.timestamp || new Date())}</span>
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

export default ChatRoom;
