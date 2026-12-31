import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, before, test } from 'node:test'
import { fileURLToPath } from 'node:url'

const zx = fileURLToPath(import.meta.resolve('zx/cli'))
const script = fileURLToPath(new URL('db-verify.mjs', import.meta.url))

const dir = mkdtempSync(join(tmpdir(), 'thothix-db-verify-'))
const composeFile = join(dir, 'compose.json')
const env = { ...process.env, COMPOSE_FILE: composeFile, COMPOSE_PROJECT_NAME: `thothix-db-verify-${process.pid}` }

const compose = (args, options) => execFileSync('docker', ['compose', ...args], { cwd: dir, env, ...options })

const sql = query =>
  compose(['exec', '-T', 'postgres', 'psql', '-X', '-v', 'ON_ERROR_STOP=1', '-U', 'checker', '-d', 'checkdb', '-c', query])

const checkBaseModel = () =>
  spawnSync(process.execPath, [zx, script, 'check-basemodel'], { cwd: dir, env, encoding: 'utf8' })

before(() => {
  writeFileSync(
    composeFile,
    JSON.stringify({
      services: {
        postgres: {
          image: 'postgres:17.12-alpine',
          environment: { POSTGRES_USER: 'checker', POSTGRES_DB: 'checkdb', POSTGRES_HOST_AUTH_METHOD: 'trust' },
          tmpfs: ['/var/lib/postgresql/data'],
          healthcheck: {
            test: ['CMD', 'pg_isready', '-h', '127.0.0.1', '-U', 'checker', '-d', 'checkdb'],
            interval: '1s',
            retries: 60
          }
        }
      }
    })
  )
  compose(['up', '-d', '--wait'])
})

after(() => {
  try {
    compose(['down', '-v'])
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
})

test('check-basemodel passes only when every table has the three BaseModel columns', () => {
  const empty = checkBaseModel()
  assert.match(empty.stdout, /No tables found/)
  assert.equal(empty.status, 1)

  sql('CREATE TABLE complete (id uuid, created_at timestamptz, updated_at timestamptz)')
  const complete = checkBaseModel()
  assert.equal(complete.status, 0, complete.stdout + complete.stderr)

  sql('CREATE TABLE stale (id uuid, created_at timestamptz)')
  const incomplete = checkBaseModel()
  assert.match(incomplete.stdout, /Tables missing BaseModel columns: stale$/m)
  assert.equal(incomplete.status, 1)
})

test('db-verify refuses table and field names that are not plain identifiers', () => {
  for (const args of [
    ['check-table', 'users \\! id'],
    ['has-field', "a'b", 'id'],
    ['missing-field', 'complete', 'id; drop']
  ]) {
    const result = spawnSync(process.execPath, [zx, script, ...args], { cwd: dir, env, encoding: 'utf8' })
    assert.equal(result.status, 1, args.join(' '))
    assert.match(result.stderr, /Invalid name/)
  }
})

test('db-verify says why when docker cannot start', () => {
  const withoutPath = Object.fromEntries(Object.entries(env).filter(([key]) => key.toUpperCase() !== 'PATH'))
  const result = spawnSync(process.execPath, [zx, script, 'status'], {
    cwd: dir,
    env: { ...withoutPath, PATH: dir },
    encoding: 'utf8'
  })
  assert.equal(result.status, 1)
  assert.match(result.stderr, /docker ENOENT/)
})
