import test from 'node:test'
import assert from 'node:assert/strict'
import { CraftCommands, recipeStock, secondsLeft } from '../../frontend/src/features/crafting/model/workshop.ts'

test('a lost crafting response survives reload under the same character and request key', () => {
  const values = new Map()
  const storage = { getItem: key => values.get(key) ?? null, setItem: (key,v) => values.set(key,v), removeItem: key => values.delete(key) }
  const action = { endpoint: 'start', body: { kind: 'mission', target_id: 8, expected_price: 5 } }
  const first = new CraftCommands(7, 3, storage)
  const pending = first.begin(action)
  assert.equal(pending.body.character_id, 3)
  assert.ok(pending.body.request_id)
  assert.deepEqual(new CraftCommands(7, 3, storage).pending, pending)
  assert.equal(new CraftCommands(7, 4, storage).pending, null)
  assert.equal(new CraftCommands(8, 3, storage).pending, null)
  assert.equal(first.begin({ endpoint: 'start', body: { kind:'mission',target_id:9,expected_price:5 } }),null)
  const resumed = new CraftCommands(7, 3, storage)
  resumed.complete()
  const next = resumed.begin(action)
  first.complete() // A late response from the previous page must keep the new receipt.
  assert.deepEqual(new CraftCommands(7, 3, storage).pending, next)
  resumed.complete()
  assert.equal(new CraftCommands(7, 3, storage).pending, null)
})
test('stock checks every ingredient and the clock releases at the server deadline', () => {
 const recipe={ingredients:[{material_id:7,quantity:2},{material_id:8,quantity:1}]}
 assert.equal(recipeStock(recipe,[{id:7,quantity:'9007199254740993'}]),false)
 assert.equal(recipeStock(recipe,[{id:7,quantity:'2'},{id:8,quantity:'1'}]),true)
 assert.equal(secondsLeft(2999,1000),2)
 assert.equal(secondsLeft(2999,2999),0)
})
