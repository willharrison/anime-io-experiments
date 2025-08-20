#!/bin/bash

# Copy current chat_history.log
cp backend/chat_history.log backend/chat_history.bak

# Build and start all containers
docker compose up -d --build

# Wait until all containers are running
echo "Waiting for all services to start..."

while true; do
  not_running=$(docker compose ps --status=running --services | wc -l)
  total=$(docker compose config --services | wc -l)
  if [ "$not_running" -eq "$total" ]; then
    break
  fi
  docker compose ps
  sleep 1
done

# Copy log into backend container
backend_id=$(docker compose ps -q backend)
docker cp backend/chat_history.bak "$backend_id":/root/chat_history.log
echo "chat_history.log restored."