import assert from 'node:assert/strict'
import test from 'node:test'
import { SaleCommand, canSell, executeSale } from '../../frontend/src/features/merchant/model/sale.ts'

const storage = () => { const data = new Map(); return { getItem: key => data.get(key) ?? null, setItem: (key, value) => data.set(key, value), removeItem: key => data.delete(key) } }
const item = { id: '9007199254740993', sell_price_credits: '9007199254740995' }
const receipt = { sale_id: '9007199254740994', character_id: 3, item_id: item.id, price_credits: item.sell_price_credits, balance_after: '9007199254740996', replayed: false }

test('lost sale restores the exact captured quote and request ID with explicit retry only', async () => {
  const disk = storage(), writes = []
  const command = new SaleCommand(1, 3, disk)
  const selected = { ...item }
  await assert.rejects(command.run(selected, async (body, accountId) => { assert.equal(accountId, 1); writes.push({ ...body }); throw Error('response lost') }))
  selected.sell_price_credits = '2'
  const restored = new SaleCommand(1, 3, disk)
  assert.equal(writes.length, 1)
  await restored.run(null, async body => { writes.push(body); return receipt })
  assert.deepEqual(writes[1], writes[0])
  assert.equal(writes[1].item_id, '9007199254740993')
  assert.equal(writes[1].expected_price, '9007199254740995')
  assert.equal(new SaleCommand(1, 3, disk).getSnapshot().pending, null)
})

test('a pending sale prevents another item and concurrent clicks from starting a new sale', async () => {
  let finish, calls = 0
  const command = new SaleCommand(1, 3, storage())
  const flight = command.run(item, () => { calls++; return new Promise((_resolve, reject) => { finish = reject }) })
  await command.run({ id: '5', sell_price_credits: '7' }, async () => { calls++; return receipt })
  finish(Error('lost')); await assert.rejects(flight)
  await command.run({ id: '5', sell_price_credits: '7' }, async () => { calls++; return receipt })
  assert.equal(calls, 1)
  assert.equal(command.getSnapshot().pending.item_id, item.id)
})

test('actor and session rejections preserve an uncertain sale; definitive sale failures clear it', async () => {
  for (const [status, code, pending] of [[401, 'unauthenticated', true], [409, 'account_changed', true], [409, 'character_changed', true], [403, 'banned', true], [403, 'csrf_invalid', true], [500, 'sale_item_unavailable', true], [404, 'sale_item_unavailable', false], [409, 'sale_item_equipped', false], [409, 'sale_conflict', false], [409, 'price_changed', false], [409, 'character_in_battle', false], [404, 'merchant_unavailable', false], [400, 'invalid_request', false]]) {
    const command = new SaleCommand(1, 3, storage())
    await assert.rejects(command.run(item, async () => { throw Error('lost') }))
    await assert.rejects(command.run(null, async () => { throw { response: { status, data: { code } } } }))
    assert.equal(Boolean(command.getSnapshot().pending), pending, code)
  }
})

test('storage failure keeps the command in memory and account/character storage scopes never cross', async () => {
  const disk = storage(), command = new SaleCommand(1, 3, disk)
  await assert.rejects(command.run(item, async () => { throw Error('lost') }))
  assert.equal(new SaleCommand(2, 3, disk).getSnapshot().pending, null)
  assert.equal(new SaleCommand(1, 4, disk).getSnapshot().pending, null)
  const broken = new SaleCommand(1, 3, { getItem() { throw Error() }, setItem() { throw Error() }, removeItem() { throw Error() } })
  await assert.rejects(broken.run(item, async () => { throw Error() }))
  const original = { ...broken.getSnapshot().pending }
  await broken.run(null, async body => { assert.deepEqual(body, original); return receipt })
  assert.equal(broken.getSnapshot().pending, null)
})

test('zero, malformed and overflowing quotes cannot start a sale or restore a command', async () => {
  for (const value of ['0', '-1', '01', '1.5', '9223372036854775808', undefined]) {
    assert.equal(canSell(value), false)
    const command = new SaleCommand(1, 3, storage())
    await command.run({ ...item, sell_price_credits: value }, async () => assert.fail('invalid sale sent'))
    assert.equal(command.getSnapshot().pending, null)
  }
  assert.equal(canSell('9223372036854775807'), true)
  const disk = storage()
  disk.setItem('merchant-sale:1:3', JSON.stringify({ character_id: 3, item_id: '9223372036854775808', expected_price: '7', request_id: 'old' }))
  assert.equal(new SaleCommand(1, 3, disk).getSnapshot().pending, null)
})

test('transport and exposed snapshot cannot mutate the stored retry payload', async () => {
  const command = new SaleCommand(1, 3, storage())
  await assert.rejects(command.run(item, async body => { body.item_id = '4'; body.expected_price = '1'; throw Error('lost') }))
  const pending = command.getSnapshot().pending
  assert.throws(() => { pending.item_id = '6' }, TypeError)
  await command.run(null, async body => {
    assert.equal(body.item_id, '9007199254740993')
    assert.equal(body.expected_price, '9007199254740995')
    return receipt
  })
})

test('late callbacks are suppressed after actor switch or unmount, while the original command settles', async () => {
  for (const fail of [false, true]) {
    let active = true, finish, callbacks = 0
    const disk = storage(), command = new SaleCommand(1, 3, disk)
    const flight = executeSale(command, item, () => new Promise((resolve, reject) => { finish = fail ? reject : resolve }), {
      current: () => active, success: () => callbacks++, failure: () => callbacks++,
    })
    active = false
    finish(fail ? Error('lost') : receipt); await flight
    assert.equal(callbacks, 0)
    assert.equal(Boolean(new SaleCommand(1, 3, disk).getSnapshot().pending), fail)
  }
  await executeSale(new SaleCommand(1, 3, storage()), item, async () => assert.fail('inactive actor sent sale'), { current: () => false, success() {}, failure() {} })
})
