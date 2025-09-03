# 🛡️ UserAuth API

![Go](https://img.shields.io/badge/Go-1.23-blue)
![Gin](https://img.shields.io/badge/Gin-Framework-orange)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Database-blue)
![Redis](https://img.shields.io/badge/Redis-Cache-red)
![Docker](https://img.shields.io/badge/Docker-Containerization-2496ED)

A **Golang-based user authentication API** with **Gin**, **PostgreSQL**, and **JWT**.  
Supports **user registration**, **login**, JWT-based authentication, and optional **Redis rate limiting**.

---

## Features

- **User Registration**: Secure signup with email and password.
- **User Login**: Authenticate users and return JWT token.
- **JWT Authentication**: Protect API endpoints with JWT tokens.
- **Redis (Optional)**: Rate-limiting support. 3 try in a minute
- **Swagger UI**: Interactive API documentation.

---

## Tech Stack

- **Backend**: Golang (Gin Framework)  
- **Database**: PostgreSQL  
- **Authentication**: JWT  
- **Containerization**: Docker  

---

## Setup Instructions

### Prerequisites

- **Docker** and **Docker Compose** installed on your machine.

### Running the Project


## Setup Instructions

### 1. Clone the repository

Open a terminal and run:

```bash
git clone <YOUR_REPO_URL>

cd userauth

Replace <YOUR_REPO_URL> with the actual Git repository link.


2. Remove any conflicting Docker containers

docker rm -f userauth-app userauth-db redis_server || true

This ensures no old containers conflict with the new setup.


3. Build and start the project

docker-compose up --build

This will:

    Build the Docker images

    Start PostgreSQL, Redis, and the Golang API

    Initialize the database if it doesn't exist

4. Access the API

    Base URL: http://localhost:8080/api

  USE THIS-
    Swagger UI: http://localhost:8080/swagger/index.html

API Endpoints
Authentication

    POST /api/signup – Register a new user

    Body:

{
  "email": "user@example.com",
  "name": "John Doe",
  "password": "password123"
}

POST /api/login – Login and receive JWT token

Body:

    {
      "email": "user@example.com",
      "password": "password123"
    }

