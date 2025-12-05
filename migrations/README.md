# Database Migrations

This directory contains SQL scripts for setting up and managing the seat_catalog database.

## Migration Order

Execute the scripts in the following order:

### 1. Create Database
```sql
-- Run this first to create the database
-- Execute as database administrator
migrations/000_create_database.sql
```

### 2. Create Schema
```sql
-- Run this to create all tables, indexes, and constraints
migrations/001_initial_schema.sql
```

### 3. Seed Data (Optional)
```sql
-- Run this to populate the database with sample data for testing
migrations/002_seed_data.sql
```

## Scripts Description

### 000_create_database.sql
- Creates the `seat_catalog` database if it doesn't exist
- Must be run as a database administrator
- Safe to run multiple times (checks if database exists)

### 001_initial_schema.sql
- Creates all database tables:
  - `aircraft_models` - Aircraft model metadata
  - `seat_groups` - Seat groups/zones
  - `seat_attributes` - Individual seat attributes
  - `seat_classifications` - Seat classification rules
- Creates indexes for performance optimization
- Sets up foreign key constraints
- Safe to run multiple times (will fail if tables already exist)

### 002_seed_data.sql
- Inserts sample data for testing:
  - 3 aircraft models (A320, B737, ATR72)
  - Sample seat groups for A320
  - Sample seat attributes for A320 (rows 1, 2, 3, 10)
  - Sample seat classifications
- Safe to run multiple times (checks for existing data)

### 003_drop_database.sql
- **WARNING**: Completely removes the database and all data
- Use with extreme caution
- Only run if you want to start fresh

## Execution Methods

### Using SQL Server Management Studio (SSMS)
1. Open SSMS
2. Connect to your SQL Server instance
3. Open each script file
4. Execute in order (000, 001, 002)

### Using sqlcmd (Command Line)
```bash
# Create database
sqlcmd -S localhost -U sa -P YourPassword -i migrations/000_create_database.sql

# Create schema
sqlcmd -S localhost -U sa -P YourPassword -d seat_catalog -i migrations/001_initial_schema.sql

# Seed data
sqlcmd -S localhost -U sa -P YourPassword -d seat_catalog -i migrations/002_seed_data.sql
```

### Using Azure Data Studio
1. Connect to your SQL Server
2. Open each script file
3. Execute in order

## Verification

After running the migrations, verify the setup:

```sql
USE seat_catalog;
GO

-- Check tables
SELECT TABLE_NAME 
FROM INFORMATION_SCHEMA.TABLES 
WHERE TABLE_TYPE = 'BASE TABLE'
ORDER BY TABLE_NAME;

-- Check aircraft models (if seeded)
SELECT * FROM aircraft_models;

-- Check seat groups (if seeded)
SELECT * FROM seat_groups;

-- Check seat attributes (if seeded)
SELECT * FROM seat_attributes;

-- Check seat classifications (if seeded)
SELECT * FROM seat_classifications;
```

## Troubleshooting

### Error: "Database already exists"
- This is normal if you've run the script before
- The script will skip creation if the database exists

### Error: "Table already exists"
- You may have already run the schema script
- Drop the database using `003_drop_database.sql` and start fresh, or
- Manually drop individual tables if needed

### Error: "Foreign key constraint violation"
- Ensure you run scripts in order (000 → 001 → 002)
- Check that referenced records exist before inserting

### Error: "Login failed"
- Verify your SQL Server credentials
- Ensure the user has appropriate permissions (db_owner or sysadmin)

## Notes

- All timestamps use `DATETIME2` with `GETDATE()` default
- Foreign keys use `ON DELETE CASCADE` for aircraft_models
- Seat group foreign key uses `ON DELETE SET NULL` to preserve classifications
- Unique constraints prevent duplicate seat positions per aircraft
- Indexes are created for common query patterns

