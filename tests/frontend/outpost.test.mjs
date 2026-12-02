import assert from 'node:assert/strict'
import test from 'node:test'
import { eventText, battleOutcomeTitles, outpostBattleDescription } from '../../frontend/src/features/combat/model/eventText.ts'
import { CombatSession } from '../../frontend/src/features/combat/model/session.ts'
import { StrikeCommand } from '../../frontend/src/features/world/model/strike.ts'

const storage = () => { const items = new Map(); return { getItem: key => items.get(key) ?? null, setItem: (key, value) => items.set(key, value), removeItem: key => items.delete(key) } }
const outpost = { id: 5, assault_key: 'order:5/2', can_attack: true }
const receipt = { damage: 8, return_damage: 3, hp: 52, captured: false, replayed: true }

test('uncertain strikes survive reload and require explicit retry of the original round and key', async () => {
  const disk = storage(), calls = []
  const first = new StrikeCommand(1, 3, disk)
  await assert.rejects(first.run(outpost, async body => { calls.push(body); throw Error('lost response') }))
  const restored = new StrikeCommand(1, 3, disk)
  await restored.run({ ...outpost, assault_key: 'order:5/3' }, async () => { throw Error('must not start a new strike') })
  await restored.run(null, async body => { calls.push(body); return receipt })
  assert.deepEqual(calls[0], calls[1])
  assert.equal(calls[1].assault_key, outpost.assault_key)
  assert.equal(restored.getSnapshot().pending, null)
  assert.equal(new StrikeCommand(1, 3, disk).getSnapshot().pending, null)
})

test('strike commands reject double clicks and isolate actor identity', async () => {
  const disk = storage(), command = new StrikeCommand(1, 3, disk)
  let resolve, calls = 0
  const run = command.run(outpost, () => { calls++; return new Promise(done => { resolve = done }) })
  await command.run(outpost, async () => { calls++; return receipt })
  assert.equal(calls, 1)
  assert.equal(new StrikeCommand(2, 3, disk).getSnapshot().pending, null)
  assert.equal(new StrikeCommand(1, 4, disk).getSnapshot().pending, null)
  resolve(receipt); await run
})

test('definitive stale-round rejection clears pending; actor and network failures preserve the receipt lookup', async () => {
  const command = new StrikeCommand(1, 3, storage())
  for (const cause of [new Error('offline'), { response: { status: 409, data: { code: 'character_changed' } } }]) {
    await assert.rejects(command.run(command.getSnapshot().pending ? null : outpost, async () => { throw cause }))
    assert.ok(command.getSnapshot().pending)
  }
  await assert.rejects(command.run(null, async () => { throw { response: { status: 409, data: { code: 'outpost_unavailable' } } } }))
  assert.equal(command.getSnapshot().pending, null)
})

test('surrendered guards have their own outcome without invented victory rewards', () => {
  assert.equal(eventText({ kind: 'surrendered', experience: '0', credits: '0' }, 'Страж'), 'Гарнизон капитулировал.')
  assert.equal(battleOutcomeTitles.surrendered, 'Гарнизон капитулировал')
  assert.equal(outpostBattleDescription('surrendered'), 'Форпост захвачен. Участники, которые нанесли урон форпосту или его стражам, получают награду за штурм.')
})

test('an ended campaign withdraws the guard without announcing a captured fort or reward', () => {
  assert.equal(eventText({ kind: 'operation_ended', experience: '0', credits: '0' }, 'Страж'), 'Операция завершена. Гарнизон покинул бой.')
  assert.equal(battleOutcomeTitles.operation_ended, 'Операция завершена')
  assert.equal(outpostBattleDescription('operation_ended'), 'Кампания закончилась. Гарнизон покинул бой. Этот форпост не был захвачен в штурме.')
  assert.equal(outpostBattleDescription('won'), null)
})

test('starting a guard battle retains the displayed assault round on explicit retry', async () => {
  const calls = []
  const character = { id: 3 }
  const result = { character, battle: { id: '1', status: 'active' } }
  const session = new CombatSession({
    current: async () => ({ character, battle: null }),
    begin: async (...args) => { calls.push(args); if (calls.length === 1) throw new Error('lost response'); return result },
  }, { current: () => true, report() {} }, { newKey: () => 'guard:request' })
  session.start()
  await session.begin(18, 24, 'order:5/2')
  assert.equal(session.getSnapshot().unconfirmed, true)
  await session.retry()
  assert.equal(calls.length, 2)
  assert.equal(calls[0][4], 'order:5/2')
  assert.equal(calls[1][4], 'order:5/2')
  assert.equal(calls[0][2], calls[1][2])
  session.stop()
})
