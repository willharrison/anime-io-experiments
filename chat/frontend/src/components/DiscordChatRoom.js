import React, { useState, useEffect, useRef } from "react";
import "./DiscordChatRoom.css";

const DiscordChatRoom = ({ username, onLogout, onUsernameChange }) => {
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState("");
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState("");
  const [activeUsers, setActiveUsers] = useState([]);

  const socketRef = useRef(null);
  const messagesEndRef = useRef(null);
  const pingIntervalRef = useRef(null);
  const reconnectTimeoutRef = useRef(null);

  // Scroll to bottom of messages
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  // Robust WebSocket connection with keepalive and reconnection
  // const connectWebSocket = () => {
  //   // Determine wsUrl as before
  //   const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  //   let wsUrl;
  //   if (process.env.NODE_ENV === "production" && process.env.REACT_APP_WS_URL) {
  //     let wsBaseUrl = process.env.REACT_APP_WS_URL;
  //     if (!wsBaseUrl.startsWith("ws://") && !wsBaseUrl.startsWith("wss://")) {
  //       wsBaseUrl =
  //         window.location.protocol === "https:"
  //           ? `wss://${wsBaseUrl}`
  //           : `ws://${wsBaseUrl}`;
  //     }
  //     if (!wsBaseUrl.includes("/api/ws")) {
  //       if (!wsBaseUrl.includes("/ws")) {
  //         wsBaseUrl = wsBaseUrl.endsWith("/")
  //           ? `${wsBaseUrl}ws`
  //           : `${wsBaseUrl}/ws`;
  //       }
  //     }
  //     const hasParams = wsBaseUrl.includes("?");
  //     const separator = hasParams ? "&" : "?";
  //     wsUrl = `${wsBaseUrl}${separator}username=${encodeURIComponent(
  //       username
  //     )}`;
  //   } else if (process.env.NODE_ENV === "production") {
  //     wsUrl = `${wsProtocol}//${
  //       window.location.host
  //     }/api/ws?username=${encodeURIComponent(username)}`;
  //   } else {
  //     wsUrl = `ws://localhost:8080/ws?username=${encodeURIComponent(username)}`;
  //   }

  //   if (socketRef.current) {
  //     socketRef.current.close();
  //   }
  //   socketRef.current = new WebSocket(wsUrl);

  //   socketRef.current.onopen = () => {
  //     setConnected(true);
  //     setError("");
  //     // Start ping interval for keepalive
  //     if (pingIntervalRef.current) clearInterval(pingIntervalRef.current);
  //     pingIntervalRef.current = setInterval(() => {
  //       if (
  //         socketRef.current &&
  //         socketRef.current.readyState === WebSocket.OPEN
  //       ) {
  //         socketRef.current.send(JSON.stringify({ type: "ping" }));
  //       }
  //     }, 20000); // every 20 seconds
  //   };

  //   socketRef.current.onclose = () => {
  //     setConnected(false);
  //     setError(
  //       "Disconnected - Connection lost. Please refresh the page to reconnect."
  //     );
  //     // Reconnect immediately (no delay)
  //     if (reconnectTimeoutRef.current)
  //       clearTimeout(reconnectTimeoutRef.current);
  //     reconnectTimeoutRef.current = setTimeout(connectWebSocket, 0);
  //     if (pingIntervalRef.current) clearInterval(pingIntervalRef.current);
  //   };

  //   socketRef.current.onerror = () => {
  //     setError("WebSocket error");
  //     setConnected(false);
  //   };

  //   socketRef.current.onmessage = (event) => {
  //     try {
  //       const message = JSON.parse(event.data);
  //       // Respond to pong or handle as needed
  //       if (message.type === "pong") {
  //         // Optionally handle pong
  //         return;
  //       }
  //       // Existing message handling logic...
  //       // (copy the original onmessage logic here)
  //       // Handle assigned_username message type (special message from server)
  //       if (message.type === "assigned_username") {
  //         const assignedUsername = message.content;
  //         if (assignedUsername && assignedUsername !== username) {
  //           localStorage.setItem("chatUsername", assignedUsername);
  //           if (onUsernameChange) onUsernameChange(assignedUsername);
  //           setMessages((prev) => [
  //             ...prev,
  //             {
  //               type: "system",
  //               content: `Your username has been changed to ${assignedUsername} because the original name was already in use.`,
  //               timestamp: new Date(),
  //             },
  //           ]);
  //         }
  //         return;
  //       }
  //       if (message.users && Array.isArray(message.users)) {
  //         setActiveUsers(message.users);
  //       }
  //       if (message.type === "userlist") return;
  //       if (message.type === "system") {
  //         const joinMatch = message.content.match(/^(.*) has joined the chat$/);
  //         const leaveMatch = message.content.match(/^(.*) has left the chat$/);
  //         if (
  //           (joinMatch || leaveMatch) &&
  //           message.users &&
  //           Array.isArray(message.users)
  //         ) {
  //           setActiveUsers(message.users);
  //         }
  //       }
  //       setMessages((prev) => {
  //         if (message.type !== "system") return [...prev, message];
  //         const isDuplicate = prev.some(
  //           (msg) =>
  //             msg.type === "system" &&
  //             msg.content === message.content &&
  //             new Date(msg.timestamp).getTime() > new Date().getTime() - 5000
  //         );
  //         if (isDuplicate) return prev;
  //         else return [...prev, message];
  //       });
  //       setTimeout(scrollToBottom, 100);
  //     } catch (err) {
  //       // Ignore parse errors
  //     }
  //   };
  // };

  // Connect to WebSocket and load chat history
  useEffect(() => {
    console.log("DiscordChatRoom mounted with username:", username);

    // Add initial system message
    setMessages([
      {
        type: "system",
        content: "Connecting to chat server...",
        timestamp: new Date(),
      },
    ]);

    // In production with Docker, we need to use the environment variables directly
    // REACT_APP_ prefix is required for Create React App to expose env vars to the browser
    let historyUrl;

    // Log the environment variables for debugging
    console.log("Environment variables:", {
      NODE_ENV: process.env.NODE_ENV,
      REACT_APP_API_URL: process.env.REACT_APP_API_URL,
      REACT_APP_WS_URL: process.env.REACT_APP_WS_URL,
    });

    // Use the API URL from environment variable in production
    if (
      process.env.NODE_ENV === "production" &&
      process.env.REACT_APP_API_URL
    ) {
      // Get the base URL from environment and ensure it has no trailing slash
      const apiBaseUrl = process.env.REACT_APP_API_URL.endsWith("/")
        ? process.env.REACT_APP_API_URL.slice(0, -1)
        : process.env.REACT_APP_API_URL;

      // Use the full URL from the environment variable
      historyUrl = `${apiBaseUrl}/history`;
      console.log("Using API URL from environment variable:", apiBaseUrl);
    } else if (process.env.NODE_ENV === "production") {
      // Fallback for production if no env var is set
      historyUrl = "/api/history";
    } else {
      // In development
      historyUrl = "http://localhost:8080/history";
    }

    console.log("Fetching chat history from:", historyUrl);
    fetch(historyUrl, {
      method: "GET",
      headers: {
        Accept: "application/json",
      },
      mode: "cors",
    })
      .then((response) => {
        console.log("History response:", response);
        if (!response.ok) {
          throw new Error(`Failed to load chat history: ${response.status}`);
        }
        // Check content type to avoid parsing HTML as JSON
        const contentType = response.headers.get("content-type");
        if (!contentType || !contentType.includes("application/json")) {
          console.error("Expected JSON but got:", contentType);
          throw new Error(
            `Invalid response format: expected JSON, got ${
              contentType || "unknown"
            }`
          );
        }
        return response.json();
      })
      .then((data) => {
        console.log("Chat history loaded:", data);
        if (Array.isArray(data) && data.length > 0) {
          setMessages(data);
        } else {
          setMessages([
            {
              type: "system",
              content: "No chat history available. Start a conversation!",
              timestamp: new Date(),
            },
          ]);
        }
        setTimeout(scrollToBottom, 100);
      })
      .catch((err) => {
        console.error("Error loading chat history:", err);
        setMessages([
          {
            type: "system",
            content: "Failed to load chat history. " + err.message,
            timestamp: new Date(),
          },
        ]);
      });

    // Connect to WebSocket using environment variables with fallbacks
    // REACT_APP_ prefix is required for Create React App to expose env vars to the browser
    const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";

    // Get WebSocket URL from environment variable or use default based on environment
    let wsUrl;

    // Force use the environment variable in production
    // This is critical to ensure we're using the correct URL
    if (process.env.NODE_ENV === "production" && process.env.REACT_APP_WS_URL) {
      // Use the provided WebSocket URL from environment
      // Make sure the username parameter is added correctly
      let wsBaseUrl = process.env.REACT_APP_WS_URL;

      // Ensure the WebSocket URL has the correct protocol
      if (!wsBaseUrl.startsWith("ws://") && !wsBaseUrl.startsWith("wss://")) {
        wsBaseUrl =
          window.location.protocol === "https:"
            ? `wss://${wsBaseUrl}`
            : `ws://${wsBaseUrl}`;
      }

      // Make sure the URL has the correct path
      if (!wsBaseUrl.includes("/api/ws")) {
        // If it doesn't have /api/ws, make sure it at least has /ws
        if (!wsBaseUrl.includes("/ws")) {
          wsBaseUrl = wsBaseUrl.endsWith("/")
            ? `${wsBaseUrl}ws`
            : `${wsBaseUrl}/ws`;
        }
      }

      // Add the username parameter
      const hasParams = wsBaseUrl.includes("?");
      const separator = hasParams ? "&" : "?";
      wsUrl = `${wsBaseUrl}${separator}username=${encodeURIComponent(
        username
      )}`;

      // Log the WebSocket URL for debugging
      console.log("Using WebSocket URL from environment variable:", wsBaseUrl);
      console.log("Final WebSocket URL:", wsUrl);
    } else if (process.env.NODE_ENV === "production") {
      // In production, use the same host with /api prefix
      wsUrl = `${wsProtocol}//${
        window.location.host
      }/api/ws?username=${encodeURIComponent(username)}`;
    } else {
      // In development, connect directly to the backend
      wsUrl = `ws://localhost:8080/ws?username=${encodeURIComponent(username)}`;
    }

    console.log("Connecting to WebSocket at:", wsUrl);

    // Create new WebSocket connection
    socketRef.current = new WebSocket(wsUrl);

    socketRef.current.onopen = (event) => {
      console.log("WebSocket connected successfully");
      setConnected(true);
      setError("");

      // The server will send the assigned username in a message
      // We'll handle it in the onmessage handler

      // Add system message about successful connection
      setMessages((prev) => [
        ...prev,
        {
          type: "system",
          content: "Connected to chat server",
          timestamp: new Date(),
        },
      ]);

      // Start ping interval for keepalive
      if (pingIntervalRef.current) clearInterval(pingIntervalRef.current);
      pingIntervalRef.current = setInterval(() => {
        if (
          socketRef.current &&
          socketRef.current.readyState === WebSocket.OPEN
        ) {
          socketRef.current.send(JSON.stringify({ type: "ping" }));
        }
      }, 20000); // every 20 seconds
    };

    socketRef.current.onmessage = (event) => {
      console.log("WebSocket message received:", event.data);
      try {
        const message = JSON.parse(event.data);
        console.log("Parsed message:", message);

        if (message.type === "pong") {
          // Optionally handle pong
          return;
        }
        // Handle assigned_username message type (special message from server)
        if (message.type === "assigned_username") {
          const assignedUsername = message.content;
          console.log("Received assigned username:", assignedUsername);

          // If the server assigned a different username (with suffix)
          if (assignedUsername && assignedUsername !== username) {
            console.log(
              `Username was modified by server: ${username} -> ${assignedUsername}`
            );
            // Update localStorage with the new username
            localStorage.setItem("chatUsername", assignedUsername);

            // Notify parent component about the username change
            if (onUsernameChange) {
              onUsernameChange(assignedUsername);
            }

            // Add system message about the username change
            setMessages((prev) => [
              ...prev,
              {
                type: "system",
                content: `Your username has been changed to ${assignedUsername} because the original name was already in use.`,
                timestamp: new Date(),
              },
            ]);
          }
          return; // Don't display the assigned_username message
        }

        // Handle user list messages
        if (message.users && Array.isArray(message.users)) {
          console.log("Received user list:", message.users);
          setActiveUsers(message.users);
        }

        // Special handling for userlist type messages (don't display them)
        if (message.type === "userlist") {
          console.log("Received userlist message, not displaying");
          return;
        }

        // Also update active users from system messages about joining/leaving
        if (message.type === "system") {
          const joinMatch = message.content.match(/^(.*) has joined the chat$/);
          const leaveMatch = message.content.match(/^(.*) has left the chat$/);

          if (
            (joinMatch || leaveMatch) &&
            message.users &&
            Array.isArray(message.users)
          ) {
            console.log(
              "Updating user list from system message:",
              message.users
            );
            setActiveUsers(message.users);
          }
        }

        // Filter out duplicate system messages
        setMessages((prev) => {
          // For regular messages, always add them
          if (message.type !== "system") {
            return [...prev, message];
          }

          // For system messages, check if we already have a similar one
          const isDuplicate = prev.some(
            (msg) =>
              msg.type === "system" &&
              msg.content === message.content &&
              new Date(msg.timestamp).getTime() > new Date().getTime() - 5000 // Within last 5 seconds
          );

          if (isDuplicate) {
            console.log(
              "Filtering out duplicate system message:",
              message.content
            );
            return prev;
          } else {
            return [...prev, message];
          }
        });

        setTimeout(scrollToBottom, 100);
      } catch (err) {
        console.error("Error parsing WebSocket message:", err);
      }
    };

    socketRef.current.onerror = (error) => {
      console.error("WebSocket error:", error);
      setError("Connection error. Please try again later.");
      setConnected(false);
    };

    socketRef.current.onclose = () => {
      console.log("WebSocket connection closed");
      setConnected(false);
      setError("Connection lost. Please refresh the page to reconnect.");
    };

    // Add current user to active users
    setActiveUsers((prev) => [...prev, username]);

    // Clean up on unmount
    return () => {
      console.log("Component unmounting, closing WebSocket connection");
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
      content: newMessage.trim(),
    };

    console.log("Sending message:", messageObj);

    try {
      socketRef.current.send(JSON.stringify(messageObj));
      setNewMessage("");
    } catch (err) {
      console.error("Error sending message:", err);
      setError("Failed to send message. Please try again.");
    }
  };

  // Format timestamp
  const formatTime = (timestamp) => {
    try {
      const date = new Date(timestamp);
      return date.toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch (err) {
      return "??:??";
    }
  };

  // Format date for message groups
  const formatDate = (timestamp) => {
    try {
      const date = new Date(timestamp);
      return date.toLocaleDateString([], {
        weekday: "long",
        month: "long",
        day: "numeric",
        year: "numeric",
      });
    } catch (err) {
      return "Unknown Date";
    }
  };

  // Get initials for avatar
  const getInitials = (name) => {
    return name ? name.charAt(0).toUpperCase() : "?";
  };

  // Group messages by user and time proximity
  const groupMessages = (messages) => {
    const groups = [];
    let currentGroup = null;

    messages.forEach((msg) => {
      // System messages are always in their own group
      if (msg.type === "system") {
        if (currentGroup) {
          groups.push(currentGroup);
          currentGroup = null;
        }
        groups.push({ system: true, message: msg });
        return;
      }

      // Check if this message should be part of the current group
      const shouldStartNewGroup =
        !currentGroup ||
        currentGroup.username !== msg.username ||
        new Date(msg.timestamp) -
          new Date(
            currentGroup.messages[currentGroup.messages.length - 1].timestamp
          ) >
          5 * 60 * 1000; // 5 minutes

      if (shouldStartNewGroup) {
        if (currentGroup) {
          groups.push(currentGroup);
        }
        currentGroup = {
          username: msg.username,
          messages: [msg],
          timestamp: msg.timestamp,
        };
      } else {
        // Add to existing group
        currentGroup.messages.push(msg);
      }
    });

    // Add the last group if it exists
    if (currentGroup) {
      groups.push(currentGroup);
    }

    return groups;
  };

  // Get unique active users
  const uniqueActiveUsers = [...new Set(activeUsers)];

  // Group the messages
  const messageGroups = groupMessages(messages);

  return (
    <div className="discord-chat">
      {/* Main Chat Area */}
      <div className="discord-main">
        {/* Header with logout button */}
        <div className="discord-header">
          <div className="discord-header-title">
            <h2>Chat Room</h2>
          </div>
          <div className="discord-header-actions">
            <button className="logout-button" onClick={onLogout}>
              Logout
            </button>
          </div>
        </div>

        <div className="messages-area">
          {messageGroups.length === 0 ? (
            <div className="no-messages">
              <div className="no-messages-title">Welcome to #general!</div>
              <div className="no-messages-subtitle">
                This is the start of the #general channel. Say hi!
              </div>
            </div>
          ) : (
            <div className="messages-container">
              {messageGroups.map((group, index) =>
                group.system ? (
                  <div key={index} className="system-message">
                    <div className="system-message-inner">
                      {group.message.content}
                    </div>
                  </div>
                ) : (
                  <div key={index} className="message-group">
                    <div className="avatar-container">
                      <div className="message-avatar">
                        {getInitials(group.username)}
                      </div>
                    </div>
                    <div className="message-content-wrapper">
                      <div className="message-header">
                        <span className="message-author">{group.username}</span>
                        <span className="message-timestamp">
                          {formatDate(group.timestamp)}{" "}
                          {formatTime(group.timestamp)}
                        </span>
                      </div>
                      {group.messages.map((msg, msgIndex) => (
                        <div key={msgIndex} className="message-text">
                          {msg.content}
                        </div>
                      ))}
                    </div>
                  </div>
                )
              )}
              <div ref={messagesEndRef} />
            </div>
          )}
        </div>

        <div className="message-input-container">
          <form className="message-form" onSubmit={sendMessage}>
            <input
              className="message-input"
              type="text"
              value={newMessage}
              onChange={(e) => setNewMessage(e.target.value)}
              placeholder={`Message #general${
                !connected ? " (disconnected)" : ""
              }`}
              disabled={!connected}
            />
            <button
              className="send-button"
              type="submit"
              disabled={!connected || !newMessage.trim()}
            >
              <svg
                width="24"
                height="24"
                viewBox="0 0 24 24"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  d="M2 21L23 12L2 3V10L17 12L2 14V21Z"
                  fill="currentColor"
                />
              </svg>
            </button>
          </form>
        </div>
      </div>

      {/* Users Sidebar - Right */}
      <div className="users-sidebar">
        <div className="users-header">
          <span>ONLINE — {uniqueActiveUsers.length}</span>
          <div
            className={`connection-status ${
              connected ? "connected" : "disconnected"
            }`}
          >
            <div
              className={`status-dot ${
                connected ? "connected" : "disconnected"
              }`}
            ></div>
            {connected ? "Connected" : "Disconnected"}
            {error && ` - ${error}`}
          </div>
        </div>
        <div className="user-list">
          {uniqueActiveUsers.map((user, index) => (
            <div key={index} className="user-item">
              <div className="user-avatar">{getInitials(user)}</div>
              <div className="user-name">{user}</div>
              <div className="user-status online"></div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default DiscordChatRoom;
