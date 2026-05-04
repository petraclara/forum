#!/bin/bash

echo "building docker image"
docker build -t forum .

echo "stop old container"
docker stop forum-container 2>/dev/null
docker rm forum-container 2>/dev/null

echo "🚀 Running new container..."
docker run -d \
  --name forum-container \
  -p 8080:8080 \
  forum

echo "✅ Forum is running at http://localhost:8080"