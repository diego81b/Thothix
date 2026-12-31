# Database Migration Notes

## Schema Alignment with Go Models

This document tracks the database schema alignment with the Go models in the Thothix application.

### Automatic creation at startup

The API creates and updates the tables of its eight models every time it starts, in one transaction, before it accepts requests.

- It adds tables, columns, indexes and constraints. It does not drop or rename tables or columns.
- If a statement fails, the database stays as it was and the API does not start: the log shows `Failed to migrate database` with the PostgreSQL error. In the development stack the container stays up without the API: fix the database, then run `docker compose restart thothix-api`.

#### Databases created before this version

Recreate the database. The first command **deletes all the data** in the Docker volumes of the project:

```bash
docker compose down -v
npm run dev
```

No script cleans or converts old rows: orphans, duplicate memberships or `text` values that are not UUIDs make the startup fail.

### Notes

- The `channels` table no longer has a `type` field, as public/private status is now determined by the presence of channel_members rows
- Foreign keys and unique memberships are declared in the Go models (see [Data constraints and disabling](#data-constraints-and-disabling))
- The simplified RBAC system (Admin, Manager, User, External) is fully implemented

### Data constraints and disabling

#### Users and projects are disabled, never deleted

- Deleting a user, through `DELETE /api/v1/users/:id` or the Clerk `user.deleted` event, sets `users.disabled_at`. The row, the messages, the files and the memberships stay, and the API refuses the user with `403`.
- Until [issue #31](https://github.com/diego81b/Thothix/issues/31) is done, the API rejects real Clerk webhook deliveries: disable a user deleted in Clerk with `DELETE /api/v1/users/:id` too. The `:id` there is the Thothix user ID (a UUID), not the Clerk ID: find it in `GET /api/v1/users` by `clerk_id`.
- Until [issue #26](https://github.com/diego81b/Thothix/issues/26) is done, any signed-in user can disable any other user, admins included, and no route enables that user again.
- A disabled user keeps email, name and Clerk ID in the database, also after the Clerk account is gone. This is intended; handle a request to erase personal data by hand.
- No API route enables a disabled user again.
- Projects follow the same rule. They have no status yet and `DELETE /api/v1/projects/:id` does nothing, so a project cannot be disabled through the API. The database refuses to delete a project that has related data.

#### Constraints declared in the models

- Every reference is a `uuid` column with a foreign key `ON DELETE RESTRICT`. The exception is `user_roles.resource_id`, which points to a project or to a channel and has no foreign key.
- A user can be a member of a project or of a channel only once.
- `channels.project_id` is optional.

#### Model order for `AutoMigrate`

`Migrate()` in `backend/internal/database/database.go` holds the list of models. It passes both `User` and `UserRole` to `AutoMigrate`, with `User` first. The foreign key of `user_roles` is declared on `User.Roles`: in the reverse order the migration fails, and with only one of the two models the key is missing without any error.

### Future Migrations

`AutoMigrate` does not cover drops, renames or data conversion. For those changes, consider:

1. Creating proper migration scripts
2. Version tracking for schema changes

### Useful Database Verification Commands

#### Check BaseModel columns alignment

```sql
-- Count BaseModel columns per table (should be 3 for all tables)
SELECT t.table_name, COUNT(c.column_name) AS basemodel_columns
FROM information_schema.tables t
LEFT JOIN information_schema.columns c
  ON c.table_schema = t.table_schema AND c.table_name = t.table_name
  AND c.column_name IN ('id', 'created_at', 'updated_at')
WHERE t.table_schema = 'public' AND t.table_type = 'BASE TABLE'
GROUP BY t.table_name
ORDER BY t.table_name;
```

#### List all tables in database

```sql
-- List all tables
\d

-- Or with SQL query
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'public' AND table_type = 'BASE TABLE' 
ORDER BY table_name;
```

#### Check specific table structure

```sql
-- Check detailed table structure
\d table_name

-- Or get all columns for a table
SELECT column_name, data_type, is_nullable, column_default
FROM information_schema.columns 
WHERE table_name = 'table_name' AND table_schema = 'public' 
ORDER BY ordinal_position;
```

#### Check which tables have specific fields

```sql
-- Check which tables have the disabled_at field
SELECT table_name
FROM information_schema.columns
WHERE table_schema = 'public' AND column_name = 'disabled_at'
GROUP BY table_name;

-- Check which tables are missing a specific field
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
  AND table_name NOT IN (
    SELECT table_name 
    FROM information_schema.columns 
    WHERE column_name = 'disabled_at' AND table_schema = 'public'
  )
ORDER BY table_name;
```

#### Docker connection commands

These commands are written for bash. On Windows, use `npm run db:connect` for an interactive SQL session.

```bash
# Connect to PostgreSQL container
docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'

# List all databases
docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "\l"'

# Execute single SQL command
docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT version();"'
```

### Line Endings Configuration

The project includes a `.gitattributes` file to ensure consistent line endings across different operating systems:

- **Shell scripts** (`.sh`) always use LF (Unix) line endings for compatibility
- **Batch scripts** (`.bat`) always use CRLF (Windows) line endings  
- **Source code files** (Go, JSON, YAML, etc.) use LF line endings
- **Docker files** use LF line endings for container compatibility

This prevents Git warnings about line ending conversions and ensures scripts work correctly on their target platforms.
