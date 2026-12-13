# Social Media Backend

A backend project built with **Go**, focused on learning backend engineering through progressively building a social media API.

The goal is to start with a simple REST API and gradually evolve it into a scalable backend system while exploring Go, databases, concurrency, distributed systems, and deployment.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend language |
| `net/http` | HTTP server and REST API |
| PostgreSQL | Database (planned) |
| Docker | Containerization (planned) |
| Redis | Caching (planned) |

## Roadmap

The project is being developed incrementally. The following checklist tracks planned features and completed work.

### 1. Core REST API
- [x] Initialize Go project
- [x] Set up project structure
- [x] Create user model
- [x] Implement basic user endpoints
- [x] Separate handler, service, and store layers
- [x] Implement PATCH endpoint for users
- [ ] Add request validation
- [ ] Complete CRUD operations for users
- [ ] Implement CRUD operations for posts
- [ ] Establish user-post relationships

### 2. Database Integration
- [ ] Integrate PostgreSQL
- [ ] Design database schema
- [ ] Implement database operations
- [ ] Handle relationships and foreign keys
- [ ] Add database migrations

### 3. Authentication & Authorization
- [ ] Implement user registration and login
- [ ] Add password hashing
- [ ] Implement JWT authentication
- [ ] Create authentication middleware
- [ ] Implement authorization and access control

### 4. Social Media Features
- [ ] User profiles
- [ ] Create and
