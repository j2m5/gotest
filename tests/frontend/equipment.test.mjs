import assert from 'node:assert/strict'
import test from 'node:test'
import { EquipmentSession, equipChoices } from '../../frontend/src/features/equipment/model/session.ts'

const view = revision => ({ character_id: 3, revision, slots: [] })
const failure = code => ({ response: { status: 409, data: { code } } })
function setup(overrides = {}) {
  const writes = [], updates = []
  const session = new EquipmentSession(1, 3, {
    current: () => true, read: async () => view('9007199254740993'),
    send: async body => { writes.push(body); return view('9007199254740994') },
    changed: () => { updates.push('changed') }, report: () => {}, ...overrides,
  })
  return { session, writes, updates }
}
test('uses exact revision and blocks same-tick duplicate writes', async () => {
  let finish
  const { session, writes } = setup({ send: body => { writes.push(body); return new Promise(resolve => { finish = resolve }) } })
  await session.reload()
  const pending = session.change('chest', '99')
  await session.change('hands', '100')
  assert.equal(writes.length, 1)
  assert.equal(writes[0].expected_revision, '9007199254740993')
  finish(view('9007199254740994')); await pending
})
test('revision conflicts reload without replaying the write', async () => {
  let reads = 0, sends = 0
  const { session } = setup({ read: async () => view(String(++reads)), send: async () => { sends++; throw failure('equipment_changed') } })
  await session.reload(); await session.change('chest', '99')
  assert.equal(reads, 2); assert.equal(sends, 1)
  assert.equal(session.getSnapshot().data.revision, '2')
  assert.match(session.getSnapshot().message, /изменилась/)
})
test('unknown result reads state and next explicit click uses new revision', async () => {
  let reads = 0, sends = 0
  const bodies = []
  const { session } = setup({ read: async () => view(String(++reads)), send: async body => { bodies.push(body); if (++sends === 1) throw Error('offline'); return view('3') } })
  await session.reload(); await session.change('chest', '99')
  assert.equal(sends, 1); assert.equal(reads, 2)
  assert.match(session.getSnapshot().message, /не получен/)
  await session.change('hands', '100')
  assert.equal(bodies[1].expected_revision, '2')
})
test('failed reconciliation disables writes until a successful fresh read', async () => {
  let reads = 0, sends = 0
  const { session } = setup({ read: async () => { if (++reads > 1) throw Error('offline'); return view('1') }, send: async () => { sends++; throw Error('offline') } })
  await session.reload(); await session.change('chest', '99'); await session.change('chest', '99')
  assert.equal(sends, 1); assert.equal(session.getSnapshot().data, null)
})
test('actor changes and unmount discard late writes and reconciliation callbacks', async () => {
  for (const mode of ['actor', 'unmount']) for (const fail of [false, true]) {
    let finish, current = true, reads = 0
    const { session, updates } = setup({ current: () => current, read: async () => { reads++; return view('1') }, send: () => new Promise((resolve, reject) => { finish = () => fail ? reject(Error('offline')) : resolve(view('2')) }) })
    await session.reload(); const pending = session.change('chest', '99')
    if (mode === 'actor') current = false
    else session.dispose()
    finish(); await pending
    assert.equal(reads, 1); assert.deepEqual(updates, [])
    assert.equal(session.getSnapshot().data.revision, '1')
  }
})
test('inactive actors cannot begin reads or writes; unmount aborts pending reads', async () => {
  let current = false, reads = 0, signal, finish
  const { session, writes } = setup({ current: () => current, read: (_account, _character, value) => { reads++; signal = value; return new Promise(resolve => { finish = resolve }) } })
  await session.reload(); await session.change('chest', '99')
  assert.equal(reads, 0); assert.equal(writes.length, 0)
  current = true; const pending = session.reload()
  session.dispose(); assert.equal(signal.aborted, true)
  finish(view('1')); await pending
  assert.equal(session.getSnapshot().data, null)
})
test('focus-style refreshes are read-only and retain no pending write intent', async () => {
  const { session, writes } = setup()
  await session.reload(); await session.reload(); await session.reload()
  assert.deepEqual(writes, [])
})
test('superseded reads cannot replace newer state', async () => {
  let finish, reads = 0
  const { session } = setup({ read: () => ++reads === 1 ? new Promise(resolve => { finish = resolve }) : Promise.resolve(view('2')) })
  const old = session.reload(); await session.reload(); finish(view('1')); await old
  assert.equal(session.getSnapshot().data.revision, '2')
})
test('paired slots prefer free slots and require explicit choice if both occupied', () => {
  const slots = [{ code: 'implant_1', template_slot: 'implant', item: { id: '1' } }, { code: 'implant_2', template_slot: 'implant', item: null }]
  assert.deepEqual(equipChoices(slots, 'implant').map(slot => slot.code), ['implant_2'])
  slots[1].item = { id: '2' }
  assert.deepEqual(equipChoices(slots, 'implant').map(slot => slot.code), ['implant_1', 'implant_2'])
})
