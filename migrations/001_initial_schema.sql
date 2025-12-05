-- Create database (run this manually if needed)
-- CREATE DATABASE seat_catalog;

-- Aircraft Models Table
CREATE TABLE aircraft_models (
    id INT PRIMARY KEY IDENTITY(1,1),
    code NVARCHAR(50) NOT NULL UNIQUE,
    name NVARCHAR(255) NOT NULL,
    manufacturer NVARCHAR(255),
    description NVARCHAR(MAX),
    created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    updated_at DATETIME2 NOT NULL DEFAULT GETDATE()
);

-- Seat Groups Table
CREATE TABLE seat_groups (
    id INT PRIMARY KEY IDENTITY(1,1),
    aircraft_id INT NOT NULL,
    name NVARCHAR(255) NOT NULL,
    code NVARCHAR(50) NOT NULL,
    description NVARCHAR(MAX),
    created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    FOREIGN KEY (aircraft_id) REFERENCES aircraft_models(id) ON DELETE CASCADE
);

-- Seat Attributes Table
CREATE TABLE seat_attributes (
    id INT PRIMARY KEY IDENTITY(1,1),
    aircraft_id INT NOT NULL,
    seat_row NVARCHAR(10) NOT NULL,
    seat_number NVARCHAR(10) NOT NULL,
    is_window BIT NOT NULL DEFAULT 0,
    is_aisle BIT NOT NULL DEFAULT 0,
    extra_legroom BIT NOT NULL DEFAULT 0,
    is_blocked BIT NOT NULL DEFAULT 0,
    has_bassinet BIT NOT NULL DEFAULT 0,
    created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    FOREIGN KEY (aircraft_id) REFERENCES aircraft_models(id) ON DELETE CASCADE,
    UNIQUE (aircraft_id, seat_row, seat_number)
);

-- Seat Classifications Table
CREATE TABLE seat_classifications (
    id INT PRIMARY KEY IDENTITY(1,1),
    aircraft_id INT NOT NULL,
    seat_group_id INT NULL,
    rule_type NVARCHAR(100) NOT NULL,
    rule_value NVARCHAR(255) NOT NULL,
    description NVARCHAR(MAX),
    is_active BIT NOT NULL DEFAULT 1,
    created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
    FOREIGN KEY (aircraft_id) REFERENCES aircraft_models(id) ON DELETE CASCADE,
    FOREIGN KEY (seat_group_id) REFERENCES seat_groups(id) ON DELETE SET NULL
);

-- Create indexes for better query performance
CREATE INDEX idx_seat_groups_aircraft_id ON seat_groups(aircraft_id);
CREATE INDEX idx_seat_attributes_aircraft_id ON seat_attributes(aircraft_id);
CREATE INDEX idx_seat_attributes_seat ON seat_attributes(aircraft_id, seat_row, seat_number);
CREATE INDEX idx_seat_classifications_aircraft_id ON seat_classifications(aircraft_id);
CREATE INDEX idx_seat_classifications_active ON seat_classifications(aircraft_id, is_active);

