-- Drop Database Script
-- WARNING: This script will delete the entire seat_catalog database and all its data
-- Use with caution! Only run this if you want to completely remove the database

USE master;
GO

-- Close all connections to the database
IF EXISTS (SELECT * FROM sys.databases WHERE name = 'seat_catalog')
BEGIN
    -- Set database to single user mode to close connections
    ALTER DATABASE seat_catalog SET SINGLE_USER WITH ROLLBACK IMMEDIATE;
    
    -- Drop the database
    DROP DATABASE seat_catalog;
    
    PRINT 'Database seat_catalog dropped successfully.';
END
ELSE
BEGIN
    PRINT 'Database seat_catalog does not exist.';
END
GO

