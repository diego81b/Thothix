#!/usr/bin/env zx

// Thothix Database Verification Script - Cross-platform with Zx
// Usage: zx scripts/db-verify.mjs [command] [args...]

import { argv, echo } from 'zx'
import { execFileSync } from 'node:child_process'

const command = argv._[0] || 'help'
const arg1 = argv._[1]
const arg2 = argv._[2]

const CONTAINER_NAME = 'postgres'

echo`=== Thothix Database Verification Utility ===`
echo``

const invalid = [arg1, arg2].find(arg => arg !== undefined && !/^\w+$/.test(arg))
if (invalid !== undefined) {
  console.error(`Invalid name '${invalid}': use letters, digits and underscores only.`)
  process.exit(1)
}

const compose = (args, options = { stdio: 'inherit' }) => {
  try {
    return execFileSync('docker', ['compose', ...args], options)
  } catch (error) {
    if (typeof error.status !== 'number') console.error(error.message)
    process.exit(error.status || 1)
  }
}

const inContainer = (program, { flags = [], args = [], ...options } = {}) =>
  compose(
    ['exec', ...flags, CONTAINER_NAME, 'sh', '-c', `exec ${program} -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"`, 'sh', ...args],
    { stdio: 'inherit', ...options }
  )

const psql = 'psql -X -v ON_ERROR_STOP=1'

const dbQuery = (query, { args = [], capture = false } = {}) =>
  inContainer(psql, {
    flags: ['-T'],
    args,
    input: query,
    encoding: 'utf8',
    stdio: ['pipe', capture ? 'pipe' : 'inherit', 'inherit']
  })

// Main command execution
switch (command) {
  case 'check-basemodel': {
    echo`Checking BaseModel columns alignment (should be 3 for all tables):`
    const rows = dbQuery(
      `SELECT t.table_name, COUNT(c.column_name)
       FROM information_schema.tables t
       LEFT JOIN information_schema.columns c
         ON c.table_schema = t.table_schema AND c.table_name = t.table_name
         AND c.column_name IN ('id', 'created_at', 'updated_at')
       WHERE t.table_schema = 'public' AND t.table_type = 'BASE TABLE'
       GROUP BY t.table_name ORDER BY t.table_name;`,
      { args: ['-tA'], capture: true }
    )
      .split('\n')
      .filter(Boolean)
      .map(line => line.trim().split('|'))

    if (rows.length === 0) {
      echo`No tables found: start the API to create them.`
      process.exit(1)
    }
    for (const [table, count] of rows) echo`${table}: ${count}`

    const incomplete = rows.filter(([, count]) => count !== '3').map(([table]) => table)
    if (incomplete.length > 0) {
      echo`Tables missing BaseModel columns: ${incomplete.join(', ')}`
      process.exit(1)
    }
    break
  }

  case 'list-tables':
    echo`Listing all tables in database:`
    dbQuery(`\\d`)
    break

  case 'check-table':
    if (!arg1) {
      echo`Usage: zx scripts/db-verify.mjs check-table <table_name>`
      process.exit(1)
    }
    echo`Checking table structure for: ${arg1}`
    dbQuery(`\\d ${arg1}`)
    break

  case 'missing-field':
    if (!arg1 || !arg2) {
      echo`Usage: zx scripts/db-verify.mjs missing-field <table_name> <field_name>`
      process.exit(1)
    }
    echo`Checking if field '${arg2}' exists in table '${arg1}':`
    dbQuery(`SELECT column_name FROM information_schema.columns WHERE table_name = '${arg1}' AND column_name = '${arg2}';`)
    break

  case 'has-field':
    if (!arg1 || !arg2) {
      echo`Usage: zx scripts/db-verify.mjs has-field <table_name> <field_name>`
      process.exit(1)
    }
    echo`Checking field '${arg2}' in table '${arg1}':`
    dbQuery(`SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_name = '${arg1}' AND column_name = '${arg2}';`)
    break

  case 'connect':
    echo`Connecting to PostgreSQL database...`
    inContainer(psql)
    break

  case 'status':
    echo`Database container status:`
    compose(['ps', CONTAINER_NAME])
    echo``
    echo`Database connection test:`
    inContainer('pg_isready', { flags: ['-T'] })
    break

  case 'help':
  default:
    echo`Usage: zx scripts/db-verify.mjs <command> [arguments]

Available commands:
  check-basemodel           - Verify BaseModel columns (id, created_at, updated_at)
  list-tables              - List all tables in the database
  check-table <table>      - Show structure of specific table
  missing-field <table> <field> - Check if field exists in table
  has-field <table> <field>     - Show field details in table
  connect                  - Connect to PostgreSQL interactively
  status                   - Show database container status

Examples:
  zx scripts/db-verify.mjs check-basemodel
  zx scripts/db-verify.mjs list-tables
  zx scripts/db-verify.mjs check-table users
  zx scripts/db-verify.mjs has-field users email
  zx scripts/db-verify.mjs connect

NPM shortcuts:
  npm run db:status        # Check database status
  npm run db:connect       # Connect interactively
  npm run db:tables        # List all tables
  npm run db:check         # Check BaseModel columns
`
    process.exit(command === 'help' ? 0 : 1)
}

echo`🎉 Database operation completed successfully!`
