# Environment Configuration Files

This directory contains environment-specific configuration files for the seat-catalog service.

## Files

- `env.local` - Local development configuration
- `env.development` - Development environment configuration
- `env.production` - Production environment configuration (template)

## Usage

The service automatically loads the appropriate environment file based on the `ENV` environment variable:

```bash
# Load local configuration
export ENV=local
go run cmd/server/main.go

# Load development configuration
export ENV=development
go run cmd/server/main.go

# Load production configuration
export ENV=production
go run cmd/server/main.go
```

## Configuration Priority

1. **Environment variables** (set in shell) - Highest priority
2. **Environment file** (`environment/env.{ENV}`)
3. **`.env` file** (only for `local` environment as fallback)
4. **Default values** (hardcoded in config)

## File Structure

Each environment file should contain:

```env
ENV=development
SERVER_PORT=8080
SERVER_HOST=localhost
DB_HOST=localhost
DB_PORT=1433
DB_USER=sa
DB_PASSWORD=YourPassword123
DB_NAME=seat_catalog
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=300
```

## Security Notes

- **Never commit sensitive credentials** to version control
- For production, use environment variables or a secure secrets management system
- The `env.production` file is a template - fill in actual values or use environment variables
- Consider using `.env.local` (gitignored) for local overrides

## Customization

You can override any configuration by:
1. Setting environment variables in your shell
2. Creating a `.env` file in the project root (for local development)
3. Modifying the environment-specific files in this directory

