# BookFlow - Booking Platform 
Service booking platform built with Go (net/http) using a layered architecture (handler → service → repository).
Supports clients and providers, JWT authentication, 
slot management, booking confirmation, and background cleanup for expired bookings.


## Features:
- Authentication

- User registration (client / provider)

- Login with JWT

- Role-based access control

- Logout (token invalidation handled client-side)

### Provider Features

- Create service

- View own services

- Create / update / delete slots

- View bookings for their services

- Update booking status (confirm / cancel)

### Client Features

- Browse services

- View available slots

- Create booking

- Confirm booking

- View own bookings

### System Features

- Slot availability management

- Booking status transitions

### Background worker:

- Cancels expired pending bookings

## Monitoring with Prometheus

The application exposes Prometheus metrics at the `/metrics` endpoint. The following metrics are collected:

### HTTP Metrics
- `http_request_duration_seconds` - Histogram of HTTP request durations
- `http_requests_total` - Counter of total HTTP requests

### Business Metrics
- `active_users` - Gauge of verified users
- `total_bookings` - Counter of total bookings created
- `active_bookings` - Gauge of pending/confirmed bookings
- `total_services` - Gauge of total services
- `total_slots` - Gauge of total slots

### Database Metrics
- `database_query_duration_seconds` - Histogram of database query durations
- `database_errors_total` - Counter of database errors

To monitor with Prometheus, add the following scrape config:

```yaml
scrape_configs:
  - job_name: 'bookflow'
    static_configs:
      - targets: ['localhost:8080']  # Replace with your app's address
    metrics_path: '/metrics'
```

- Runs at configurable interval

## Architecture

### Project follows Layered Architecture:
```
internal/
├── handlers/     → HTTP layer (validation, parsing, response)
├── services/     → Business logic
├── repositories/ → Database access
├── middleware/   → Auth, logging, role control
├── models/       → Domain models
```

### Flow
```
HTTP Request -> Handler -> Service (business rules, validation) -> Repository (DB) -> PostgreSQL
```
## Endpoints:

### Auth

```plantuml
Public:

- POST /api/v1/auth/register - register user(as provider or client)
- POST /api/v1/auth/verify - verifies the user’s email using a 6-digit verification code.
- POST /api/v1/auth/login - login (returns a JWT, Login is blocked if the user’s email is not verified)
- POST /api/v1/auth/resend-verification - resends verification code
Protected:

- POST /api/v1/auth/logout - logout (requires authentication)

```
### Users

```plantuml
- GET /api/v1/users/me (Authenticated) - returns the profile of the currently authenticated user
  (used by frontend)

Admin only:
- GET /api/v1/admin/users - returns a list of all users
- DELETE /api/v1/admin/users/{id} - deletes a user
```

### Services

```plantuml
Public

- GET /api/v1/services - returns a list of all services
- GET /api/v1/services/{id} - returns details of a specific service by its ID.

Provider only:

- POST /api/v1/services - creates a new service
- PATCH /api/v1/services/{id} - partially updates a service fields 
- DELETE /api/v1/services/{id} - deletes a service (intended for the owner/provider)

```
### Slots

```plantuml
Public:

- GET /api/v1/services/{serviceId}/slots - lists available slots for a specific service.

Provider only:

- POST /api/v1/services/{serviceId}/slots - creates a new slot for a service
- DELETE /api/v1/services/{serviceId}/slots/{slotId} - deletes a slot
```


### Bookings
```plantuml
Client only:

- POST /api/v1/bookings - creates a booking for the authenticated client
- GET /api/v1/bookings/me - lists bookings belonging to the authenticated client. Requires:
- POST /api/v1/bookings/{id}/confirm - client confirms a booking by booking ID

Provider only:

- GET /api/v1/provider/bookings - lists bookings relevant to the authenticated provider
- POST /api/v1/provider/bookings - provider creates a booking for a client
```

---

Contributors

- [Aiya Zhakupova](https://github.com/Aiya594)
- [Aizada Sembayeva](https://github.com/AizaSembaeva)## Docker Deployment

This project includes a frontend, backend, PostgreSQL database, Prometheus, Grafana, and Node Exporter.

### Run with Docker Compose

1. Copy `.env.example` to `.env` and update values as needed.
2. Build and start the stack:
   ```powershell
   docker compose up --build -d
   ```
3. Open:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Prometheus: http://localhost:9090
   - Grafana: http://localhost:3001

### Run with Docker Swarm

1. Initialize swarm if needed:
   ```powershell
   docker swarm init
   ```
2. Build the images locally:
   ```powershell
   docker compose build
   ```
3. Deploy the stack:
   ```powershell
   docker stack deploy -c docker-stack.yml bookflow
   ```
4. Inspect service replicas:
   ```powershell
   docker service ls
   docker service ps bookflow_backend
   ```
