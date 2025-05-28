# Real-time Chat Application

A real-time chat application with a Go backend and React frontend.

## Features

- Real-time messaging using WebSockets
- Username suffixing for duplicate names (e.g., "will", "will#2", "will#3")
- Chat history persistence
- Responsive UI with desktop and mobile layouts
- User logout functionality

## Docker Setup

### Running the Backend Only

To run just the backend server:

```bash
# Navigate to the project root
cd /path/to/anime-io-experiments/chat

# Build and run the Docker container
docker build -t chat-backend ./backend
docker run -p 8080:8080 -v $(pwd)/backend/chat_history.log:/root/chat_history.log chat-backend
```

### Using Docker Compose

To run the entire application with Docker Compose:

```bash
# Navigate to the project root
cd /path/to/anime-io-experiments/chat

# Start the services
docker-compose up -d

# To stop the services
docker-compose down
```

## Development Setup

### Backend

```bash
cd backend
go run simple_main.go
```

The backend server will run on http://localhost:8080

### Frontend

```bash
cd frontend
npm install
npm start
```

The frontend development server will run on http://localhost:3000

## Deploying to a Server

1. Clone the repository on your server
2. Navigate to the project directory
3. Run `docker-compose up -d` to start the services
4. The backend will be available at http://your-server-ip:8080

## Frontend Configuration

If you deploy the backend to a different URL, update the WebSocket connection URL in:
- `frontend/src/components/DiscordChatRoom.js`

## Notes

- The chat history is stored in `backend/chat_history.log`
- The Docker setup mounts this file as a volume to persist chat history between container restarts
