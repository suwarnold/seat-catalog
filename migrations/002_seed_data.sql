-- Seed Data Script
-- This script populates the database with sample data for testing
-- Run this after 001_initial_schema.sql

USE seat_catalog;
GO

-- Insert sample aircraft models
IF NOT EXISTS (SELECT 1 FROM aircraft_models WHERE code = 'A320')
BEGIN
    INSERT INTO aircraft_models (code, name, manufacturer, description)
    VALUES 
        ('A320', 'Airbus A320', 'Airbus', 'Narrow-body aircraft, single-aisle jet airliner'),
        ('B737', 'Boeing 737', 'Boeing', 'Narrow-body aircraft, short to medium-range twinjet'),
        ('ATR72', 'ATR 72', 'ATR', 'Twin-turboprop regional airliner');
    PRINT 'Sample aircraft models inserted.';
END
ELSE
BEGIN
    PRINT 'Aircraft models already seeded.';
END
GO

-- Insert sample seat groups for A320 (assuming ID = 1)
DECLARE @A320_ID INT = (SELECT id FROM aircraft_models WHERE code = 'A320');
IF @A320_ID IS NOT NULL
BEGIN
    IF NOT EXISTS (SELECT 1 FROM seat_groups WHERE aircraft_id = @A320_ID AND code = 'EXIT')
    BEGIN
        INSERT INTO seat_groups (aircraft_id, name, code, description)
        VALUES 
            (@A320_ID, 'Exit Row', 'EXIT', 'Emergency exit row with extra legroom'),
            (@A320_ID, 'Front Zone', 'FRONT', 'Front section of the aircraft'),
            (@A320_ID, 'Premium Zone', 'PREMIUM', 'Premium seating area with enhanced comfort');
        PRINT 'Sample seat groups for A320 inserted.';
    END
END
GO

-- Insert sample seat attributes for A320 (assuming ID = 1)
DECLARE @A320_ID INT = (SELECT id FROM aircraft_models WHERE code = 'A320');
IF @A320_ID IS NOT NULL
BEGIN
    IF NOT EXISTS (SELECT 1 FROM seat_attributes WHERE aircraft_id = @A320_ID AND seat_row = '1' AND seat_number = 'A')
    BEGIN
        INSERT INTO seat_attributes (aircraft_id, seat_row, seat_number, is_window, is_aisle, extra_legroom, is_blocked, has_bassinet)
        VALUES 
            -- Row 1 (Exit Row)
            (@A320_ID, '1', 'A', 1, 0, 1, 0, 0),  -- Window, extra legroom
            (@A320_ID, '1', 'B', 0, 0, 1, 0, 0),  -- Middle, extra legroom
            (@A320_ID, '1', 'C', 0, 1, 1, 0, 0),  -- Aisle, extra legroom
            (@A320_ID, '1', 'D', 0, 1, 1, 0, 0),  -- Aisle, extra legroom
            (@A320_ID, '1', 'E', 0, 0, 1, 0, 0),  -- Middle, extra legroom
            (@A320_ID, '1', 'F', 1, 0, 1, 0, 0),  -- Window, extra legroom
            
            -- Row 2
            (@A320_ID, '2', 'A', 1, 0, 0, 0, 1),  -- Window, bassinet
            (@A320_ID, '2', 'B', 0, 0, 0, 0, 0),
            (@A320_ID, '2', 'C', 0, 1, 0, 0, 0),
            (@A320_ID, '2', 'D', 0, 1, 0, 0, 0),
            (@A320_ID, '2', 'E', 0, 0, 0, 0, 0),
            (@A320_ID, '2', 'F', 1, 0, 0, 0, 0),
            
            -- Row 3
            (@A320_ID, '3', 'A', 1, 0, 0, 0, 0),
            (@A320_ID, '3', 'B', 0, 0, 0, 0, 0),
            (@A320_ID, '3', 'C', 0, 1, 0, 0, 0),
            (@A320_ID, '3', 'D', 0, 1, 0, 0, 0),
            (@A320_ID, '3', 'E', 0, 0, 0, 0, 0),
            (@A320_ID, '3', 'F', 1, 0, 0, 0, 0),
            
            -- Row 10 (Blocked seat example)
            (@A320_ID, '10', 'A', 1, 0, 0, 1, 0);  -- Window, blocked
        PRINT 'Sample seat attributes for A320 inserted.';
    END
END
GO

-- Insert sample seat classifications for A320 (assuming ID = 1)
DECLARE @A320_ID INT = (SELECT id FROM aircraft_models WHERE code = 'A320');
DECLARE @EXIT_GROUP_ID INT = (SELECT id FROM seat_groups WHERE aircraft_id = @A320_ID AND code = 'EXIT');
DECLARE @PREMIUM_GROUP_ID INT = (SELECT id FROM seat_groups WHERE aircraft_id = @A320_ID AND code = 'PREMIUM');

IF @A320_ID IS NOT NULL
BEGIN
    IF NOT EXISTS (SELECT 1 FROM seat_classifications WHERE aircraft_id = @A320_ID AND rule_type = 'paid')
    BEGIN
        INSERT INTO seat_classifications (aircraft_id, seat_group_id, rule_type, rule_value, description, is_active)
        VALUES 
            (@A320_ID, @PREMIUM_GROUP_ID, 'paid', 'Zone 1', 'Premium Zone 1 is paid seating', 1),
            (@A320_ID, @EXIT_GROUP_ID, 'extra_legroom', 'Row 1', 'Exit row has extra legroom', 1),
            (@A320_ID, NULL, 'extra_legroom', 'Row 1-3', 'Rows 1-3 have extra legroom', 1),
            (@A320_ID, NULL, 'restricted', 'Row 2A', 'Row 2A has bassinet and is restricted', 1),
            (@A320_ID, NULL, 'blocked', 'Row 10A', 'Row 10A is blocked', 1);
        PRINT 'Sample seat classifications for A320 inserted.';
    END
END
GO

PRINT 'Seed data insertion completed.';
GO

