import assert from 'node:assert/strict'
import test from 'node:test'
import { PurchaseCommand, canAfford, executePurchase } from '../../frontend/src/features/merchant/model/purchase.ts'

const storage = () => { const data = new Map(); return { getItem: key => data.get(key) ?? null, setItem: (key, value) => data.set(key, value), removeItem: key => data.delete(key) } }
const offer = { id: 2, price_credits: '30' }
const receipt = { item_id: '9007199254740993', character_id: 3 }

test('unknown purchase persists exact payload across reload and only retries manually', async () => {
  const disk = storage(), writes = []
  const first = new PurchaseCommand(1, 3, disk)
  await assert.rejects(first.run(offer, async body => { writes.push(body); throw new Error('lost response') }))
  assert.ok(first.getSnapshot().pending)
  const restored = new PurchaseCommand(1, 3, disk)
  assert.equal(writes.length, 1)
  await restored.run(null, async body => { writes.push(body); return receipt })
  assert.deepEqual(writes[0], writes[1])
  assert.equal(restored.getSnapshot().pending, null)
  assert.equal(new PurchaseCommand(1, 3, disk).getSnapshot().pending, null)
})

test('pending purchase cannot be replaced, concurrent clicks cannot double charge', async () => {
  let finish, calls = 0
  const command = new PurchaseCommand(1, 3, storage())
  const promise = command.run(offer, async () => { calls++; return new Promise(resolve => { finish = resolve }) })
  await command.run({ id: 4, price_credits: '20' }, async () => { calls++ })
  assert.equal(calls, 1)
  finish(receipt); await promise
})

test('account and character pending commands remain isolated and storage failure is recoverable in memory', async () => {
  const disk = storage()
  const first = new PurchaseCommand(1, 3, disk)
  await assert.rejects(first.run(offer, async () => { throw new Error('offline') }))
  assert.equal(new PurchaseCommand(2, 3, disk).getSnapshot().pending, null)
  assert.equal(new PurchaseCommand(1, 4, disk).getSnapshot().pending, null)
  const broken = new PurchaseCommand(1, 3, { getItem() { throw Error() }, setItem() { throw Error() }, removeItem() { throw Error() } })
  await assert.rejects(broken.run(offer, async () => { throw Error() }))
  const pending = broken.getSnapshot().pending
  await broken.run(null, async body => { assert.deepEqual(body, pending); return receipt })
  assert.equal(broken.getSnapshot().pending, null)
})

test('definitive rejection clears pending; server failure keeps original request', async () => {
  const command = new PurchaseCommand(1, 3, storage())
  await assert.rejects(command.run(offer, async () => { throw { response: { status: 500, data: { code: 'internal_error' } } } }))
  assert.ok(command.getSnapshot().pending)
  await assert.rejects(command.run(null, async () => { throw { response: { status: 409, data: { code: 'insufficient_funds' } } } }))
  assert.equal(command.getSnapshot().pending, null)
})

test('affordability preserves integer precision and rejects unavailable balances', () => {
  assert.equal(canAfford('9007199254740992', '9007199254740993'), false)
  assert.equal(canAfford('9007199254740993', '9007199254740993'), true)
  assert.equal(canAfford(undefined, '20'), false)
})

test('actor switch discards late success and failure callbacks but settles the original command', async () => {
  for (const fail of [false, true]) {
    let valid = true, finish, updates = 0
    const disk = storage(), command = new PurchaseCommand(1, 3, disk)
    const flight = executePurchase(command, offer, () => new Promise((resolve, reject) => { finish = fail ? reject : resolve }), {
      current: () => valid, success: () => updates++, failure: () => updates++,
    })
    valid = false
    finish(fail ? new Error('lost response') : receipt)
    await flight
    assert.equal(updates, 0)
    assert.equal(Boolean(new PurchaseCommand(1, 3, disk).getSnapshot().pending), fail)
    assert.equal(new PurchaseCommand(1, 4, disk).getSnapshot().pending, null)
  }
})

test('an inactive actor cannot start or replay a purchase', async () => {
  let calls = 0
  const command = new PurchaseCommand(1, 3, storage())
  await executePurchase(command, offer, async () => { calls++; return receipt }, { current: () => false, success() {}, failure() {} })
  assert.equal(calls, 0)
  assert.equal(command.getSnapshot().pending, null)
})

test('authentication and actor rejection before receipt lookup retain the unknown purchase', async () => {
  const command = new PurchaseCommand(1, 3, storage())
  await assert.rejects(command.run(offer, async () => { throw Error('lost receipt') }))
  const original = command.getSnapshot().pending
  for (const [status, code] of [[401, 'unauthenticated'], [409, 'account_changed'], [409, 'character_changed'], [403, 'banned']]) {
    await assert.rejects(command.run(null, async body => {
      assert.deepEqual(body, original)
      throw { response: { status, data: { code } } }
    }))
    assert.deepEqual(command.getSnapshot().pending, original)
  }
})
