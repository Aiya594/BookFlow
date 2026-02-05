## Endpoints:

### Auth
Public:
- POST /api/v1/auth/register - register user(as provider or client)
- POST /api/v1/auth/login - login (returns a JWT)

Protected:
- POST /api/v1/auth/logout - logout (requires authentication)


### Users
- GET /api/v1/users/me (Authenticated) - returns the profile of the currently authenticated user 
(used by frontend)


### Services
Public
- GET /api/v1/services - returns a list of all services
- GET /api/v1/services/{id} - returns details of a specific service by its ID.

Provider only:
- POST /api/v1/services  - creates a new service(requires valid JWT)
- PATCH /api/v1/services/{id} - partially updates a service fields (requires valid JWT)
- DELETE /api/v1/services/{id} - deletes a service (intended for the owner/provider). (requires valid JWT, not presented on frontend)

### Slots 
Public:
- GET /api/v1/services/{serviceId}/slots - lists available slots for a specific service.

Provider only:
- POST /api/v1/services/{serviceId}/slots - creates a new slot for a service
- PATCH /api/v1/services/{serviceId}/slots/{slotId} - partially updates a slot(not presented on frontend)
- DELETE /api/v1/services/{serviceId}/slots/{slotId} - deletes a slot

### Bookings
Client only:
- POST /api/v1/bookings - creates a booking for the authenticated client
- GET /api/v1/bookings/me - lists bookings belonging to the authenticated client. Requires:
- POST /api/v1/bookings/{id}/confirm - client confirms a booking by booking ID

Provider only:
- GET /api/v1/provider/bookings - lists bookings relevant to the authenticated provider
- POST /api/v1/provider/bookings - provider creates a booking for a client (not presented on frontend)
- PUT /api/v1/bookings/{id}/status - provider updates booking status (not presented on frontend)


