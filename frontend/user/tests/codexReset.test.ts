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

test('prefers reset_outlook combined global-or-banked probabilities like source homepage', () => {
  const f = parseCodexResetForecast({
    ...sample,
    official_signal: null,
    probabilities: { rounded_24h: 11, rounded_48h: 20 },
    confidence: 'medium',
    reset_outlook: {
      scope: 'global_or_new_banked',
      confidence: 'low',
      probabilities: { rounded_24h: 18, rounded_48h: 32 },
    },
  }, NOW)
  assert.ok(f)
  assert.equal(f.prob24h, 18)
  assert.equal(f.prob48h, 32)
  assert.equal(f.confidence, 'low')
})

test('calendar marks verified resets, latest reset and banked updates in UTC months', async () => {
  const { parseCodexResetCalendar } = await import('../src/utils/codexReset.ts')
  const calendar = parseCodexResetCalendar({
    updated_at: '2026-12-20T15:21:48.000Z',
    events: [
      { date: '2026-11-01', group: 'credits', confirmed: true, announced_at: '2026-11-01T22:32:56.000Z' },
      { date: '2026-11-12', group: 'credits', confirmed: true, announced_at: '2026-11-12T22:28:26.000Z' },
      { date: '2026-11-24', group: 'credits', confirmed: true, announced_at: '2026-11-24T18:43:21.000Z' },
      { date: '2026-11-26', group: 'credits', confirmed: true, announced_at: '2026-11-26T06:01:43.000Z' },
      { date: '2026-12-02', group: 'reset', confirmed: true, announced_at: '2026-12-02T04:46:02.000Z' },
      { date: '2026-12-03', group: 'reset', confirmed: true, announced_at: '2026-12-03T07:27:55.000Z' },
      { date: '2026-12-12', group: 'reset', confirmed: true, announced_at: '2026-12-12T04:00:02.000Z' },
      { date: '2026-12-12', group: 'reset', confirmed: false, announced_at: '2026-12-12T04:09:55.000Z' },
      { date: '2026-12-19', group: 'reset', confirmed: true, announced_at: '2026-12-19T21:56:02.000Z' },
      { date: '2026-12-19', group: 'reset', confirmed: false, announced_at: '2026-12-19T22:21:11.000Z' },
    ],
  }, Date.parse('2026-12-20T15:22:00.000Z'))

  assert.ok(calendar)
  assert.deepEqual(calendar.months.map((m) => `${m.year}-${m.month}`), ['2026-11', '2026-12'])
  const kind = (date: string) => calendar.months.flatMap((m) => m.days).find((d) => d.date === date)?.kind
  assert.equal(kind('2026-11-01'), 'banked')
  assert.equal(kind('2026-11-12'), 'banked')
  assert.equal(kind('2026-11-24'), 'banked')
  assert.equal(kind('2026-11-26'), 'banked')
  assert.equal(kind('2026-12-02'), 'reset')
  assert.equal(kind('2026-12-03'), 'reset')
  assert.equal(kind('2026-12-12'), 'reset')
  assert.equal(kind('2026-12-19'), 'last')
  assert.equal(calendar.months[1].days.find((d) => d.date === '2026-12-21')?.future, true)
})

test('calendar rejects stale timeline data', async () => {
  const { parseCodexResetCalendar } = await import('../src/utils/codexReset.ts')
  assert.equal(parseCodexResetCalendar({
    updated_at: '2026-12-19T00:00:00.000Z',
    events: [{ date: '2026-12-19', group: 'reset', confirmed: true, announced_at: '2026-12-19T21:56:02.000Z' }],
  }, Date.parse('2026-12-20T15:22:00.000Z')), null)
})
