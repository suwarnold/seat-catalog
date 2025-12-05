-- Create Database Script
-- Run this script first to create the seat_catalog database
-- Execute this as a database administrator

-- Check if database exists, if not create it
IF NOT EXISTS (SELECT * FROM sys.databases WHERE name = 'seat_catalog')
BEGIN
    CREATE DATABASE seat_catalog;
    PRINT 'Database seat_catalog created successfully.';
END
ELSE
BEGIN
    PRINT 'Database seat_catalog already exists.';
END
GO

-- Use the database
USE seat_catalog;
GO

