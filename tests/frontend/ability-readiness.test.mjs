import assert from 'node:assert/strict'
import test from 'node:test'
import { nextAbilityRefreshMs, projectActions } from '../../frontend/src/features/abilities/model/readiness.ts'

const loadout = () => ({
  observed_at: '2026-11-08T10:00:00Z', global_ready_at: '2026-11-08T10:00:01.500Z', global_cooldown_ms: 1500,
  character: { hp: 100, hp_current: 100, mp: 100, mp_current: 0, regeneration: {
    hp_baseline: 100, mp_baseline: 0, hp_remainder: 0, mp_remainder: 0,
    hp_updated_at: '2026-11-08T10:00:00Z', mp_updated_at: '2026-11-08T10:00:00Z',
    observed_at: '2026-11-08T10:00:00Z', hp_full_restore_ms: 300000, mp_full_restore_ms: 60000,
  }},
  abilities: [{ id: 1, code: 'basic_attack', name: 'Удар', description: 'Удар по цели', icon: null, attack_type: 'melee',
    rank: 1, damage: 10, heal: 0, mp_cost: 2, cooldown_ms: 1000, effective_cooldown_ms: 1000, ready_at: '2026-11-08T10:00:01Z', availability: 'cooldown' }],
})
test('ability deadlines use server time plus elapsed time and preserve priority', () => {
  const source = loadout()
  assert.equal(projectActions(source, 0)[0].reason, 'cooldown')
  assert.equal(projectActions(source, 1000)[0].reason, 'global_cooldown')
  assert.equal(projectActions(source, 1499)[0].ready, false)
  assert.equal(projectActions(source, 1500)[0].ready, true)
  assert.equal(projectActions(source, -500)[0].remainingMs, 1000)
})
test('energy regenerates into readiness while contextual blocks and defeat remain explicit', () => {
  const source = loadout()
  source.global_ready_at = null; source.abilities[0].ready_at = null
  assert.equal(projectActions(source, 0)[0].reason, 'insufficient_energy')
  assert.equal(projectActions(source, 1200)[0].ready, true)
  assert.equal(projectActions(source, 1200, 'Бой завершён')[0].ready, false)
  source.character.regeneration.hp_baseline = 0
  assert.equal(projectActions(source, 0)[0].reason, 'defeated')
  source.abilities = []
  assert.deepEqual(projectActions(source, 1000), [])
})
test('wall clock changes cannot skip a cooldown', t => {
  t.mock.method(Date, 'now', () => 1e15)
  assert.equal(projectActions(loadout(), 500)[0].remainingMs, 500)
})

test('each ability preserves its attack type and own cooldown independently of the global cooldown', () => {
  const source = loadout()
  source.abilities[0].attack_type = 'melee'
  source.abilities.push({ ...source.abilities[0], id: 2, attack_type: 'force', cooldown_ms: 8000, effective_cooldown_ms: 8000, ready_at: null })
  const actions = projectActions(source, 0)
  assert.equal(actions[0].attackType, 'melee')
  assert.equal(actions[0].cooldownMs, 1000)
  assert.equal(actions[1].attackType, 'force')
  assert.equal(actions[1].cooldownMs, 8000)
  assert.equal(actions[1].reason, 'global_cooldown')
  assert.equal(projectActions(source, 1500)[1].ready, true)
})

test('the ability bar displays the effective cooldown and follows both server deadlines', () => {
  const source = loadout()
  source.global_cooldown_ms = 1400
  source.global_ready_at = '2026-11-08T10:00:01.400Z'
  Object.assign(source.abilities[0], { cooldown_ms: 6000, effective_cooldown_ms: 5600, ready_at: '2026-11-08T10:00:05.600Z' })
  source.abilities.push({ ...source.abilities[0], id: 2, ready_at: null })
  const [personal, global] = projectActions(source, 700)
  assert.equal(personal.cooldownMs, 5600)
  assert.equal(personal.cooldownFraction, 0.875)
  assert.equal(global.cooldownFraction, 0.5)
  assert.equal(projectActions(source, 1400)[1].ready, true)
  assert.equal(projectActions(source, 5599)[0].ready, false)
  assert.equal(projectActions(source, 5600)[0].ready, true)
})

test('upgraded abilities preserve their rank and ability id in the projected action', () => {
  const source = loadout()
  Object.assign(source.abilities[0], { rank: 2, damage: 34, mp_cost: 12 })
  const [action] = projectActions(source, 0)
  assert.equal(action.id, 1)
  assert.equal(action.rank, 2)
  assert.equal(action.damage, 34)
  assert.equal(action.cost, 12)
})

test('the next UI update wakes at a fractional cooldown boundary between regular ticks', () => {
  const source = loadout()
  source.global_ready_at = '2026-11-08T10:00:01.486Z'
  source.abilities[0].ready_at = '2026-11-08T10:00:05.941Z'
  assert.equal(nextAbilityRefreshMs(source, 1400.2), 86)
  assert.equal(nextAbilityRefreshMs(source, 1486), 100)
  assert.equal(nextAbilityRefreshMs(source, 5940.7), 1)
  assert.equal(nextAbilityRefreshMs(source, 6000), 100)
  assert.equal(projectActions(source, 5940)[0].label, '0,1 с')
  assert.equal(projectActions(source, 5941)[0].ready, true)
})
