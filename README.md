docker-compose up --build

http://localhost:3000

#Для запуска проекта
student@yu01edu-78:~/social-network$ docker ps
student@yu01edu-78:~/social-network$ mkdir -p ~/.docker/cli-plugins/
student@yu01edu-78:~/social-network$ curl -SL https://github.com/docker/compose/releases/download/v2.26.1/docker-compose-linux-x86_64 -o ~/.docker/cli-plugins/docker-compose
student@yu01edu-78:~/social-network$ chmod +x ~/.docker/cli-plugins/docker-compose
student@yu01edu-78:~/social-network$ docker compose up --build -V запуск
docker compose down для сброса

# Social Network

A full-stack social network application with Go backend and Vue.js frontend.

## Features

- User registration and login with sessions and cookies
- Followers and following with follow requests
- Posts with privacy settings (public, almost private, private)
- Comments on posts
- Groups with invitations and events
- Private messaging and group chats with WebSocket
- Notifications
- Image uploads (JPEG, PNG, GIF)
- Responsive Vue.js frontend with routing

## Tech Stack

- **Backend**: Go with Gorilla WebSocket, SQLite, golang-migrate
- **Frontend**: Vue.js 3 with Vue Router, Pinia, Axios, Vite
- **Database**: SQLite with migrations
- **Containerization**: Docker and Docker Compose

## Getting Started

1. Ensure Docker and Docker Compose are installed
2. Clone the repository
3. Run `docker-compose up --build` to build and start the services
4. Access the frontend at http://localhost:3000
5. Backend API available at http://localhost:8080

The application will display links in the terminal upon startup.

## API Endpoints

- POST /api/register - User registration
- POST /api/login - User login
- POST /api/logout - User logout
- GET /api/profile - Get user profile
- POST /api/profile/update - Update profile
- POST /api/upload/avatar - Upload avatar
- GET /api/posts - Get posts
- POST /api/posts/create - Create post
- POST /api/comments/create - Create comment
- GET /api/groups - Get groups
- POST /api/groups/create - Create group
- POST /api/groups/join - Join group
- POST /api/events/create - Create event
- GET /api/chat/messages - Get messages
- POST /api/chat/send - Send message
- GET /api/notifications - Get notifications
- POST /api/notifications/read - Mark notification as read
- WebSocket /ws - Real-time chat

## Database

The application uses SQLite with migrations. Tables include users, posts, follows, groups, group_members, comments, notifications, messages, events, event_responses.

## User Flow

1. Register or login
2. View feed with posts
3. Create posts with optional images
4. Follow/unfollow users
5. Comment on posts
6. Create/join groups
7. Chat privately or in groups
8. Receive notifications

## Stopping the Application

Run `docker-compose down` to stop and remove containers.