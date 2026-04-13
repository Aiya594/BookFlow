CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,

    role VARCHAR(20) NOT NULL
        CHECK (role IN ('client', 'provider', 'admin')),

    language VARCHAR(5) DEFAULT 'en',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    email_verified BOOLEAN NOT NULL DEFAULT false,
    email_verification_code_hash TEXT,
    email_verification_expires_at TIMESTAMPTZ
);

CREATE TABLE services (
    id SERIAL PRIMARY KEY,
    provider_id INT NOT NULL,
    name VARCHAR(150) NOT NULL,
    type VARCHAR(100) NOT NULL,
    description TEXT,
    price NUMERIC(10,2) NOT NULL,
    location VARCHAR(150),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_provider
        FOREIGN KEY (provider_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

CREATE TABLE slots (
    id SERIAL PRIMARY KEY,
    service_id INT NOT NULL,
    date DATE NOT NULL,
    is_available BOOLEAN NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,

    CONSTRAINT fk_schedule_service
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE,

    CONSTRAINT chk_time
        CHECK (end_time > start_time),

    -- moved from ALTER TABLE into main schema
    CONSTRAINT slots_service_start_unique
        UNIQUE (service_id, start_time)
);

CREATE TABLE bookings (
    id SERIAL PRIMARY KEY,
    service_id INT NOT NULL,
    slot_id INT NOT NULL,
    user_id INT NOT NULL,

    status VARCHAR(20) NOT NULL
        CHECK (status IN ('pending', 'confirmed', 'cancelled')),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_booking_slot
        FOREIGN KEY (slot_id)
        REFERENCES slots(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_booking_service
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_booking_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_services_type ON services(type);
CREATE INDEX idx_services_location ON services(location);
CREATE INDEX idx_bookings_service ON bookings(service_id);
CREATE INDEX idx_bookings_user ON bookings(user_id);




-- select * from users;

-- select * from bookings;

-- select * from services;

-- select * from slots;










-- DROP TABLE IF EXISTS bookings;
-- DROP TABLE IF EXISTS services;
-- DROP TABLE IF EXISTS users;
-- DROP TABLE IF EXISTS slots;
--
-- CREATE TABLE users (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(100) NOT NULL,
--     email VARCHAR(150) UNIQUE NOT NULL,
--     password_hash TEXT NOT NULL,
--     role VARCHAR(20) NOT NULL CHECK (role IN ('client', 'provider')),
--     language VARCHAR(5) DEFAULT 'en',
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );
--
-- CREATE TABLE services (
--     id SERIAL PRIMARY KEY,
--     provider_id INT NOT NULL,
--     name VARCHAR(150) NOT NULL,
--     type VARCHAR(100) NOT NULL,
--     description TEXT,
--     price NUMERIC(10,2) NOT NULL,
--     location VARCHAR(150),
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
--
--     CONSTRAINT fk_provider
--         FOREIGN KEY (provider_id)
--         REFERENCES users(id)
--         ON DELETE CASCADE
-- );
--
-- CREATE TABLE slots (
--     id SERIAL PRIMARY KEY,
--     service_id INT NOT NULL,
--     date DATE NOT NULL,
--     is_available BOOLEAN NOT NULL,
--     start_time TIMESTAMP NOT NULL,
--     end_time TIMESTAMP NOT NULL,
--
--     CONSTRAINT fk_schedule_service
--         FOREIGN KEY (service_id)
--         REFERENCES services(id)
--         ON DELETE CASCADE,
--
--     CONSTRAINT chk_time CHECK (end_time > start_time)
-- );
--
-- CREATE TABLE bookings (
--     id SERIAL PRIMARY KEY,
--     service_id INT NOT NULL,
--     slot_id INT NOT NULL,
--     user_id INT NOT NULL,
--     status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled', '')),
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
--
--     CONSTRAINT fk_booking_slot
--         FOREIGN KEY (slot_id)
--         REFERENCES slots(id)
--         ON DELETE CASCADE,
--
--     CONSTRAINT fk_booking_service
--         FOREIGN KEY (service_id)
--         REFERENCES services(id)
--         ON DELETE CASCADE,
--
--     CONSTRAINT fk_booking_user
--         FOREIGN KEY (user_id)
--         REFERENCES users(id)
--         ON DELETE CASCADE
-- );
--
--
-- CREATE INDEX idx_services_type ON services(type);
-- CREATE INDEX idx_services_location ON services(location);
-- CREATE INDEX idx_bookings_service ON bookings(service_id);
-- CREATE INDEX idx_bookings_user ON bookings(user_id);
--
--
-- ALTER TABLE slots
-- ADD CONSTRAINT slots_service_start_unique
-- UNIQUE (service_id, start_time);
--
-- ALTER TABLE users
--   ADD COLUMN IF NOT EXISTS email_verified boolean NOT NULL DEFAULT false,
--   ADD COLUMN IF NOT EXISTS email_verification_code_hash text,
--   ADD COLUMN IF NOT EXISTS email_verification_expires_at timestamptz;
--
-- ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
--
-- ALTER TABLE users
--   ADD CONSTRAINT users_role_check
--   CHECK (role IN ('client', 'provider', 'admin'));


