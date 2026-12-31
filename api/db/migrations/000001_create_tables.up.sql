CREATE TABLE events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name varchar(100) NOT NULL,
    slug varchar(200) NOT NULL UNIQUE,
    venue varchar(200) NOT NULL,
    start_time timestamptz NOT NULL,
    end_time timestamptz NOT NULL CHECK (end_time > start_time),
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE ticket_types (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    event_id uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    type VARCHAR(100) NOT NULL CHECK (type IN ('vip', 'general')),
    price_cents int NOT NULL CHECK (price_cents > 0),
    capacity int NOT NULL CHECK (capacity > 0),
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (event_id, type)
);

CREATE TABLE bookings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    ticket_type_id uuid NOT NULL REFERENCES ticket_types (id) ON DELETE RESTRICT,
    email varchar(100) NOT NULL,
    name varchar(200) NOT NULL,
    phone varchar(10) NOT NULL CHECK (phone ~ '^[0-9]{10}$'),
    quantity int NOT NULL CHECK (quantity > 0),
    status varchar(50) NOT NULL CHECK (status IN ('booked', 'cancelled')) DEFAULT 'booked',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bookings_ticket_type_id ON bookings (ticket_type_id);

