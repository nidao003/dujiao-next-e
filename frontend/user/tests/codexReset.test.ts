import test from 'node:test'
import assert from 'node:assert/strict'
import { codexResetDisplayStats, isCodexResetProduct, parseCodexResetForecast } from '../src/utils/codexReset.ts'

const NOW = Date.parse('2026-12-19T07:30:00.000Z')

const sample = {
  updated_at: '2026-12-19T07:27:48.968Z',
  probabilities: { rounded_24h: 10, rounded_48h: 19, commitment: 0.93, signal_percent: 93 },
  confidence: 'medium',
  last_reset_at: '2026-12-12T04:00:02.000Z',
  age_days: 7.1,
  official_signal: {
    url: 'https://x.com/thsottiaux/status/2134162240869916889',
    window: { label: 'by 4 PM PT on Dec 19', end_at: '2026-12-20T00:00:00.000Z' },
  },
}

test('parses forecast with official commitment signal', () => {
  const f = parseCodexResetForecast(sample, NOW)
  assert.ok(f)
  assert.equal(f.prob24h, 10)
  assert.equal(f.prob48h, 19)
  assert.equal(f.commitmentPercent, 93)
  assert.equal(f.signalWindowEndAt, '2026-12-20T00:00:00.000Z')
  assert.equal(f.ageDays, 7.1)
})

test('expired commitment window hides the signal but keeps model probabilities', () => {
  const fresh = { ...sample, updated_at: '2026-12-19T23:30:00.000Z' }
  const f = parseCodexResetForecast(fresh, Date.parse('2026-12-20T01:00:00.000Z'))
  assert.ok(f)
  assert.equal(f.commitmentPercent, null)
  assert.equal(f.prob24h, 10)
})

test('no official signal means no commitment percent', () => {
  const f = parseCodexResetForecast({ ...sample, official_signal: null }, NOW)
  assert.ok(f)
  assert.equal(f.commitmentPercent, null)
})

test('stale or malformed data returns null so the card hides instead of showing fake numbers', () => {
  assert.equal(parseCodexResetForecast({ ...sample, updated_at: '2026-12-18T00:00:00.000Z' }, NOW), null)
  assert.equal(parseCodexResetForecast({ ...sample, probabilities: { rounded_24h: '10' } }, NOW), null)
  assert.equal(parseCodexResetForecast(null, NOW), null)
  assert.equal(parseCodexResetForecast({}, NOW), null)
})

test('only ChatGPT / Codex products show the reset card', () => {
  assert.equal(isCodexResetProduct('chatgpt-plus-ph-cdk'), true)
  assert.equal(isCodexResetProduct('codex-credits'), true)
  assert.equal(isCodexResetProduct('gpt-pro-100-ph'), true)
  assert.equal(isCodexResetProduct('claude-pro'), false)
  assert.equal(isCodexResetProduct('gemini-pro-5tb'), false)
  assert.equal(isCodexResetProduct(null), false)
})

test('display stats: commitment replaces model probabilities, never side by side', () => {
  const f = parseCodexResetForecast(sample, NOW)
  assert.ok(f)
  assert.deepEqual(codexResetDisplayStats(f), [{ kind: 'commitment', percent: 93 }])
  const noSignal = parseCodexResetForecast({ ...sample, official_signal: null }, NOW)
  assert.ok(noSignal)
  assert.deepEqual(codexResetDisplayStats(noSignal), [
    { kind: 'next24h', percent: 10 },
    { kind: 'next48h', percent: 19 },
  ])
})
