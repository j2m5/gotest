import assert from 'node:assert/strict'
import test from 'node:test'
import { invasionSummary } from '../../frontend/src/features/world/model/invasion.ts'

const invasion = {
  status: 'active', role: 'attacker', progress: 1 + 4 / 9, required_progress: 12,
  combat_progress: 1, outpost_progress: 4 / 9, outposts_held: 1, outposts_total: 5,
  attacker: { name: 'Республика' }, defender: { name: 'Империя' },
}

test('Manaan displays the same fractional combined score and contributions for either side', () => {
  const attack = invasionSummary(invasion)
  const defense = invasionSummary({ ...invasion, role: 'defender' })
  assert.equal(attack.counter, 'Захват — 1,44 из 12')
  assert.equal(attack.breakdown, 'Боевой вклад: 1. Форпосты: 0,44.')
  assert.equal(attack.holdings, 'Форпосты атакующих: 1 из 5.')
  assert.equal(attack.counter, defense.counter)
  assert.equal(attack.breakdown, defense.breakdown)
})

test('an active near-threshold score never reads as victory', () => {
  assert.equal(invasionSummary({ ...invasion, progress: 11.999999 }).counter, 'Захват — 11,99 из 12')
  assert.equal(invasionSummary({ ...invasion, progress: 1.15 }).counter, 'Захват — 1,15 из 12')
  assert.equal(invasionSummary({ ...invasion, progress: 0 }).counter, 'Захват — 0 из 12')
})

test('final states retain their recorded score and name the winning faction', () => {
  const captured = invasionSummary({ ...invasion, status: 'captured', progress: 12 })
  assert.equal(captured.counter, 'Захват — 12 из 12')
  assert.equal(captured.outcome, 'Республика захватила планету.')
  const repelled = invasionSummary({ ...invasion, status: 'repelled' })
  assert.equal(repelled.counter, 'Захват — 1,44 из 12')
  assert.equal(repelled.outcome, 'Империя удержала планету.')
})

test('invasions without counted outposts describe this operation rather than the planet', () => {
  const summary = invasionSummary({ ...invasion, outposts_held: 0, outposts_total: 0, outpost_progress: 0 })
  assert.equal(summary.holdings, 'В этом вторжении форпосты пока не участвуют.')
  assert.equal(summary.breakdown, 'Боевой вклад: 1. Форпосты: 0.')
  for (const status of ['captured', 'repelled']) {
    const archived = invasionSummary({ ...invasion, status, outposts_held: 0, outposts_total: 0, outpost_progress: 0 })
    assert.equal(archived.holdings, 'В этой операции форпосты не участвовали.')
  }
})

test('active and archived capped totals explain the limit without fabricating an equation', () => {
  for (const status of ['active', 'captured', 'repelled']) {
    const summary = invasionSummary({ ...invasion, status, progress: 12, combat_progress: 11, outpost_progress: 4 / 3 })
    assert.equal(summary.counter, 'Захват — 12 из 12')
    assert.equal(summary.breakdown, 'Боевой вклад: 11. Форпосты: 1,33. В шкалу засчитывается не более 12.')
    assert(!summary.breakdown.includes('='))
  }
})
