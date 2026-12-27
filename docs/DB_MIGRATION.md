# Database Migration Notes

## Schema Alignment with Go Models

This document tracks the database schema alignment with the Go models in the Thothix application.

### Completed Migrations

#### 2025-06-13: Added system_role to users table

**Problem**: The `users` table was missing the `system_role` field required by the User model.

**Solution**: Added the `system_role` column to the users table:

```sql
ALTER TABLE users ADD COLUMN system_role text DEFAULT 'user';
```

**Verification**:

- The field was successfully added with the correct type and default value
- All existing users will have the default role of 'user'
- The backend starts without errors and can handle the new field

#### 2025-06-13: BaseModel alignment - Added updated_by field

**Problem**:

1. The `BaseModel` Go struct was missing the `updated_by` field for tracking who made updates
2. Several database tables were missing the `updated_by` column
3. The `channel_members` table was missing the `created_at` column

**Solution**:

1. Updated `BaseModel` Go struct to include `UpdatedBy string` field
2. Updated `BeforeUpdate` hook to automatically set `updated_by` from context
3. Added missing columns to all tables:

```sql
-- Add updated_by to all tables
ALTER TABLE users ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE projects ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE project_members ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE channels ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE messages ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE files ADD COLUMN updated_by text DEFAULT '';
ALTER TABLE channel_members ADD COLUMN updated_by text DEFAULT '';

-- Add missing created_at to specific tables
ALTER TABLE channel_members ADD COLUMN created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE project_members ADD COLUMN created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP;
```

**Verification**:

- All tables now have the complete BaseModel fields: `id`, `created_by`, `created_at`, `updated_by`, `updated_at`
- The `project_members` table correctly has both `created_at` (from BaseModel) and `joined_at` (specific field)
- Backend starts without errors and can handle all new fields
- GORM hooks will automatically populate `updated_by` on updates

### Current Schema Status

All tables are now aligned with the Go models:

✅ **users** - Complete with system_role field  
✅ **projects** - Aligned  
✅ **project_members** - Aligned  
✅ **channels** - Aligned (type field removed as expected)  
✅ **channel_members** - Aligned  
✅ **messages** - Aligned  
✅ **files** - Aligned (has some extra fields but no conflicts)  

### Notes

- The `channels` table no longer has a `type` field, as public/private status is now determined by the presence of channel_members rows
- The `files` table has some extra fields (`uploaded_by`, `uploaded_at`) that don't conflict with the Go model
- Foreign keys and unique memberships are declared in the Go models, but a running database does not have them yet (see [Data constraints and disabling](#data-constraints-and-disabling))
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

#### Effect on a running database

The API does not migrate the schema at startup, so these model changes alter no existing table. The types, foreign keys and unique constraints reach a running database only with the schema migration work ([issue #20](https://github.com/diego81b/Thothix/issues/20)). That migration has to handle rows that break the new rules: orphans, duplicate memberships and `text` values that are not UUIDs.

The API does need the new column. Without it every protected route answers `500`. Add it to an existing database before running this version:

```sql
ALTER TABLE users ADD COLUMN disabled_at timestamptz;
```

#### Model order for `AutoMigrate`

Pass both `User` and `UserRole` to `AutoMigrate`, with `User` first. The foreign key of `user_roles` is declared on `User.Roles`: in the reverse order the migration fails, and with only one of the two models the key is missing without any error.

### Future Migrations

For future schema changes, consider:

1. Creating proper migration scripts
2. Adding database migration automation to the startup process
3. Version tracking for schema changes

### Useful Database Verification Commands

#### Check BaseModel columns alignment

```sql
-- Count BaseModel columns per table (should be 5 for all tables)
SELECT table_name, COUNT(*) as basemodel_columns 
FROM information_schema.columns 
WHERE table_schema = 'public' 
  AND column_name IN ('id', 'created_by', 'created_at', 'updated_by', 'updated_at') 
GROUP BY table_name 
ORDER BY table_name;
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
-- Check which tables have updated_by field
SELECT table_name 
FROM information_schema.columns 
WHERE table_schema = 'public' AND column_name = 'updated_by' 
GROUP BY table_name;

-- Check which tables are missing a specific field
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
  AND table_name NOT IN (
    SELECT table_name 
    FROM information_schema.columns 
    WHERE column_name = 'updated_by' AND table_schema = 'public'
  )
ORDER BY table_name;
```

#### Docker connection commands

```bash
# Connect to PostgreSQL container
docker-compose exec postgres psql -U postgres -d thothix-db

# List all databases
docker-compose exec postgres psql -U postgres -c "\l"

# Execute single SQL command
docker-compose exec postgres psql -U postgres -d thothix-db -c "SELECT version();"
```

### Line Endings Configuration

The project includes a `.gitattributes` file to ensure consistent line endings across different operating systems:

- **Shell scripts** (`.sh`) always use LF (Unix) line endings for compatibility
- **Batch scripts** (`.bat`) always use CRLF (Windows) line endings  
- **Source code files** (Go, JSON, YAML, etc.) use LF line endings
- **Docker files** use LF line endings for container compatibility

This prevents Git warnings about line ending conversions and ensures scripts work correctly on their target platforms.
