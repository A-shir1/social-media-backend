# Social Media Backend

A social media REST API built with **Go** as a learning project. The goal is to progressively explore backend engineering, databases, concurrency, distributed systems, and deployment.

## Tech Stack

- **Go** – Backend language
- **net/http** – HTTP server
- **PostgreSQL** – Database (planned)
- **Docker** – Containerization (planned)
- **Redis** – Caching (planned)

## Roadmap

### 1. Core REST API
- [x] Initialize project and structure
- [x] Implement basic user endpoints
- [x] Separate handler, service, and store layers
- [x] Implement PATCH for users
- [ ] Add request validation
- [ ] Complete user and post CRUD
- [ ] Establish user-post relationships

### 2. Database & Authentication
- [ ] Integrate PostgreSQL and migrations
- [ ] Design database schema and relationships
- [ ] Implement registration and login
- [ ] Add password hashing and JWT authentication
- [ ] Implement authorization middleware

### 3. Social Media Features
- [ ] User profiles
- [ ] Comments and likes
- [ ] Follow/unfollow users
- [ ] Pagination, filtering, and search

### 4. Backend Engineering
- [ ] Improve error handling and logging
- [ ] Add unit and integration tests
- [ ] Explore Go concurrency
- [ ] Implement Redis caching
- [ ] Add background workers and message queues

### 5. Deployment & Distributed Systems
- [ ] Dockerize application
- [ ] Set up Docker Compose and CI/CD
- [ ] Deploy application
- [ ] Add monitoring and observability
- [ ] Explore Kubernetes and gRPC
- [ ] Learn database scaling, replication, and load balancing
- [ ] Explore consistency, fault tolerance, and microservices

## Goal

Build incrementally, focusing not just on implementing features but understanding the concepts, design decisions, and trade-offs behind production-ready backend systems.
