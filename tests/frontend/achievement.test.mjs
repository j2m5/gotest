import assert from 'node:assert/strict'
import test from 'node:test'
import { eventText } from '../../frontend/src/features/combat/model/eventText.ts'

const won = { sequence: 3, kind: 'won', experience: '12', credits: '8' }
const achievement = { code: 'capital_elite_victory', name: 'Защитник столицы', cartel_coins: '5' }
const announcement = 'Получено достижение «Защитник столицы». Монеты картеля +5.'

test('ordinary and historical wins keep the original reward text', () => {
  assert.equal(eventText(won, 'Элита'), 'Победа! Опыт: +12, кредиты: +8.')
  for (const kind of ['started', 'defeated', 'retreated', 'expired']) {
    assert.ok(!eventText({ ...won, kind, achievement }, 'Элита').includes(achievement.name))
  }
})

test('the journal uses the server title and exact cartel coin amount', () => {
  const reward = { ...won, achievement: { ...achievement, name: 'Другой подвиг', cartel_coins: '9007199254740993' } }
  assert.ok(eventText(reward, 'Элита').replaceAll('\u00a0', ' ').endsWith('Получено достижение «Другой подвиг». Монеты картеля +9 007 199 254 740 993.'))
})

test('an achievement and item drop both remain visible in the winning journal entry', () => {
  const reward = { ...won, achievement, loot: { item_id: '9007199254740993', template: { name: 'Трофейный шлем' } } }
  const text = eventText(reward, 'Элита')
  assert.match(text, /Опыт: \+12, кредиты: \+8\./)
  assert.match(text, /Добыча: Трофейный шлем\./)
  assert.ok(text.includes(announcement))
})
