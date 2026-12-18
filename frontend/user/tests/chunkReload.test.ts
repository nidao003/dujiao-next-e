import assert from 'node:assert/strict'
import test from 'node:test'
import { isChunkLoadError } from '../src/utils/chunkReload.ts'

test('recognizes stale chunk dynamic import failures', () => {
    assert.equal(isChunkLoadError(new TypeError('Failed to fetch dynamically imported module: https://x/assets/PersonalCenter-OLD.js')), true)
    assert.equal(isChunkLoadError(new Error('error loading dynamically imported module')), true)
    assert.equal(isChunkLoadError(new Error('Importing a module script failed.')), true)
    assert.equal(isChunkLoadError(Object.assign(new Error('Loading chunk 42 failed'), { name: 'ChunkLoadError' })), true)
})

test('does not treat ordinary errors as chunk failures', () => {
    assert.equal(isChunkLoadError(new Error('Network request failed')), false)
    assert.equal(isChunkLoadError(new Error('401 unauthorized')), false)
    assert.equal(isChunkLoadError(null), false)
    assert.equal(isChunkLoadError(undefined), false)
})
