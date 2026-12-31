import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const realmFile = join(root, 'keycloak', 'thothix-realm.json')
const prodFile = 'docker-compose.keycloak.yml'
const required = [
  'KC_DB_URL_HOST',
  'KC_DB_URL_DATABASE',
  'KC_DB_USERNAME',
  'KC_DB_PASSWORD',
  'KC_BOOTSTRAP_ADMIN_USERNAME',
  'KC_BOOTSTRAP_ADMIN_PASSWORD',
  'KC_HOSTNAME',
  'THOTHIX_WEB_URL'
]

const readRealm = () => {
  assert.ok(existsSync(realmFile), 'keycloak/thothix-realm.json is missing')
  return JSON.parse(readFileSync(realmFile, 'utf8'))
}

const composeConfig = (...files) => {
  for (const file of files) assert.ok(existsSync(join(root, file)), `${file} is missing`)

  const args = ['compose', ...files.flatMap(file => ['-f', file]), 'config', '--no-interpolate', '--format', 'json']
  return JSON.parse(execFileSync('docker', args, { cwd: root, encoding: 'utf8' }))
}

const mounts = ({ volumes = [] }) =>
  volumes
    .filter(({ type }) => type === 'bind')
    .map(({ source, target }) => `${source.replaceAll('\\', '/').split('/keycloak/').at(-1)} ${target}`)
    .sort()

const keys = value =>
  value && typeof value === 'object' ? Object.entries(value).flatMap(([key, child]) => [key, ...keys(child)]) : []

test('the realm holds no users and no secrets', () => {
  const forbidden = ['users', 'secret', 'credentials', 'password']

  assert.deepEqual(
    keys(readRealm()).filter(key => forbidden.includes(key.toLowerCase())),
    []
  )
})

test('thothix-web accepts only authorization code with PKCE and a local return', () => {
  const realm = readRealm()
  const client = id => realm.clients.find(({ clientId }) => clientId === id)
  const web = client('thothix-web')

  assert.deepEqual(web.redirectUris, ['${THOTHIX_WEB_URL:http://localhost:30001}/*'])
  assert.deepEqual(web.webOrigins, ['+'])
  assert.equal(web.attributes['post.logout.redirect.uris'], '+')
  assert.equal(web.attributes['pkce.code.challenge.method'], 'S256')
  assert.equal(web.publicClient, true)
  assert.equal(web.standardFlowEnabled, true)
  assert.equal(web.directAccessGrantsEnabled, false)
  assert.notEqual(web.implicitFlowEnabled, true)
  assert.equal(client('thothix-api').bearerOnly, true)
  assert.equal(realm.bruteForceProtected, true)
  assert.equal(realm.clientScopes, undefined)
})

test('the production compose mounts only the realm and stays separate', () => {
  const prod = composeConfig(prodFile)
  const dev = composeConfig('docker-compose.yml', 'docker-compose.dev.yml')
  const { keycloak } = prod.services

  assert.equal(prod.name, 'thothix-keycloak')
  assert.deepEqual(Object.keys(prod.services), ['keycloak'])
  assert.deepEqual(mounts(keycloak), ['thothix-realm.json /opt/keycloak/data/import/thothix-realm.json'])
  assert.deepEqual(Object.keys(keycloak.networks), ['coolify'])
  assert.equal(prod.networks.coolify.external, true)
  assert.equal(keycloak.environment.KC_DB, 'postgres')
  assert.deepEqual(keycloak.command, ['start', '--import-realm'])
  assert.equal(keycloak.environment.KC_PROXY_HEADERS, 'xforwarded')
  assert.equal(keycloak.environment.KC_HTTP_ENABLED, 'true')
  assert.equal(keycloak.image, 'quay.io/keycloak/keycloak:26.8.4')
  assert.equal(dev.services.keycloak?.image, keycloak.image)
  assert.deepEqual(dev.services.keycloak.healthcheck, keycloak.healthcheck)
  assert.deepEqual(mounts(dev.services.postgres), [
    'dev/create-database.sql /docker-entrypoint-initdb.d/02-create-keycloak.sql'
  ])
  assert.deepEqual(mounts(dev.services.keycloak), [
    'dev/thothix-users-0.json /opt/keycloak/data/import/thothix-users-0.json',
    'thothix-realm.json /opt/keycloak/data/import/thothix-realm.json'
  ])
  assert.deepEqual(dev.services.keycloak.command, ['start-dev', '--import-realm'])
  assert.equal(dev.services.keycloak.environment.KC_HOSTNAME, 'http://localhost:8081')
})

test('the production compose stops when a variable is missing or empty', async t => {
  assert.ok(existsSync(join(root, prodFile)), `${prodFile} is missing`)

  const dir = mkdtempSync(join(tmpdir(), 'thothix-keycloak-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  const envFile = join(dir, 'env')
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !required.includes(name)))

  for (const name of required) {
    for (const [state, line] of [
      ['missing', []],
      ['empty', [`${name}=`]]
    ]) {
      await t.test(`${name} ${state}`, () => {
        const others = required.filter(other => other !== name).map(other => `${other}=value`)
        writeFileSync(envFile, [...others, ...line].join('\n'))

        const { status, stderr } = spawnSync('docker', ['compose', '--env-file', envFile, '-f', prodFile, 'config'], {
          cwd: root,
          env,
          encoding: 'utf8'
        })

        assert.notEqual(status, 0)
        assert.match(stderr, new RegExp(`required variable ${name} is missing a value`))
      })
    }
  }
})
