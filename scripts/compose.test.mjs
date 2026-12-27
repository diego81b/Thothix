import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))

const publishedPorts = (...files) => {
  const args = ['compose', ...files.flatMap(file => ['-f', file]), 'config', '--no-interpolate', '--format', 'json']
  const { services } = JSON.parse(execFileSync('docker', args, { cwd: root, encoding: 'utf8' }))

  return Object.entries(services)
    .flatMap(([name, { ports = [] }]) =>
      ports.map(({ host_ip = '0.0.0.0', published, target }) => `${name} ${host_ip}:${published}:${target}`)
    )
    .sort()
}

test('only the dev overlay publishes ports, on 127.0.0.1', () => {
  assert.deepEqual(publishedPorts('docker-compose.yml'), [])
  assert.deepEqual(publishedPorts('docker-compose.yml', 'docker-compose.dev.yml'), [
    'postgres 127.0.0.1:5432:5432',
    'thothix-api 127.0.0.1:30000:30000'
  ])
})

test('npm has no staging commands', () => {
  const { scripts } = JSON.parse(readFileSync(new URL('../package.json', import.meta.url), 'utf8'))

  assert.deepEqual(
    Object.keys(scripts).filter(name => name.startsWith('staging')),
    []
  )
})
