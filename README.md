## Endpoints:

### Auth

Public:

- POST /api/v1/auth/register - register user(as provider or client)
- POST /api/v1/auth/verify - verifies the user’s email using a 6-digit verification code.
- POST /api/v1/auth/login - login (returns a JWT, Login is blocked if the user’s email is not verified.)

Protected:

- POST /api/v1/auth/logout - logout (requires authentication)

### Users

- GET /api/v1/users/me (Authenticated) - returns the profile of the currently authenticated user
  (used by frontend)

Admin only:

- GET /api/v1/admin/users - returns a list of all users
- DELETE /api/v1/admin/users/{id} - deletes a user


### Services

Public

- GET /api/v1/services - returns a list of all services
- GET /api/v1/services/{id} - returns details of a specific service by its ID.

Provider only:

- POST /api/v1/services - creates a new service(requires valid JWT)
- PATCH /api/v1/services/{id} - partially updates a service fields (requires valid JWT)
- DELETE /api/v1/services/{id} - deletes a service (intended for the owner/provider). (requires valid JWT)

### Slots

Public:

- GET /api/v1/services/{serviceId}/slots - lists available slots for a specific service.

Provider only:

- POST /api/v1/services/{serviceId}/slots - creates a new slot for a service
- DELETE /api/v1/services/{serviceId}/slots/{slotId} - deletes a slot

### Bookings

Client only:

- POST /api/v1/bookings - creates a booking for the authenticated client
- GET /api/v1/bookings/me - lists bookings belonging to the authenticated client. Requires:
- POST /api/v1/bookings/{id}/confirm - client confirms a booking by booking ID

Provider only:

- GET /api/v1/provider/bookings - lists bookings relevant to the authenticated provider
- POST /api/v1/provider/bookings - provider creates a booking for a client
