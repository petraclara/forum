# Forum Project

A lightweight, robust web forum built with Go and SQLite, featuring a modern, responsive UI unified by a custom purple theme. This application provides a platform for users to register, create posts, participate in discussions through comments, and react using likes or dislikes.

## Features

- **User Authentication:** 
  - Secure registration and login system.
  - Passwords hashed using bcrypt.
  - Session-based authentication using cookies.
- **Post Management:** 
  - Authenticated users can create textual posts.
  - Assign single or multiple categories to a post.
- **Interactions:**
  - Comment on posts to start or join discussions.
  - Like or dislike posts (limited to one reaction per post per user).
- **Filtering & Discovery:**
  - View an aggregation of all posts.
  - Filter posts by specific categories (e.g., tech).
  - View a personalized feed of your own created posts.
  - See all posts you've previously liked.
- **Responsive UI:** A cleanly structured frontend utilizing Go HTML templates and Vanilla CSS. 
- **Docker Ready:** Easy to spin up and deploy using Docker.

## Architecture & Tech Stack

The project adheres to a clean, decoupled Go application layout ensuring logical separation of concerns.

- **Backend**: Go (Golang)
- **Database**: SQLite3 (`forum.db`)
- **Frontend**: HTML5, CSS3, Vanilla JS, Go `html/template`
- **Containerization**: Docker, Docker Compose

### Project Structure (Highlight)
- **`pkg/`**: Reusable core backend logic (auth checking, db drivers, data models).
- **`internal/`**: Application-specific logic handling HTTP requests, repositories for SQL queries, and middleware (auth/logging).
- **`ui/`**: Frontend assets (`/static`) and HTML templates (`/templates`).
- **`cmd/`**: The application's entry point.

## Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) (if running directly)
- [Docker](https://www.docker.com/) (recommended)

### Running with Docker

1. Clone the repository and `cd` into the project directory:
   ```bash
   git clone <repository-url>
   cd forum
   ```
2. Build and start the container:
   ```bash
   docker-compose up --build
   ```
3. Open your browser and navigate to `http://localhost:8080`.

### Running Locally

1. Download the required dependencies:
   ```bash
   go mod tidy
   ```
2. Start the application:
   ```bash
   go run ./cmd/...
   ```
3. Visit the forum at `http://localhost:8080`.

## Security Flow
- **Session Management**: All interactive events (posting, commenting, liking) are protected routes. The middleware accurately validates sessions by referencing the secure token stored in cookies and matching it against the database. Unregistered guests are strictly limited to viewing content only.

## Authors
- **Clare Gisore**: Frontend Developer
- **Richard Ochola**: Project Manager && Frontend Developer
- **Geremy Wanga**: Backend Developer
- **Phil Aturo**: Backend Developer
- **Faimali Imali**: DevOps
