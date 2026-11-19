import assert from 'node:assert/strict'
import test from 'node:test'
import { eventText } from '../../frontend/src/features/combat/model/eventText.ts'

const template = {
  id: 31, code: 'salvaged_head', name: 'Трофейный шлем', description: 'Боевая добыча',
  class_id: 1, slot: 'head', required_level: 10, quality: 'standard', icon: '/images/items/head.png',
  stats: { mastery: 2, endurance: 3, power: 0, force_tech_power: 0, accuracy: 0, alacrity: 0, critical: 0, defense: 0, shield: 0, absorption: 0, armor_rating: 5 },
}
const won = {
  sequence: 5, kind: 'won', actor: 'system', ability_code: '', ability_name: '',
  damage: 0, healing: 0, character_hp: 40, character_mp: 20, npc_hp: 0,
  experience: '12', credits: '8', occurred_at: '2026-11-16T10:00:00Z',
}

test('victory journal includes the awarded item snapshot name and keeps currency rewards', () => {
  const text = eventText({ ...won, loot: { item_id: '9007199254740993', template } }, 'Дроид')
  assert.match(text, /Опыт: \+12, кредиты: \+8\./)
  assert.match(text, /Добыча: Трофейный шлем\./)
})

test('legacy and no-drop victories remain readable without an item reward', () => {
  assert.equal(eventText(won, 'Дроид'), 'Победа! Опыт: +12, кредиты: +8.')
})

test('nonwinning journal entries never announce item rewards', () => {
  for (const kind of ['started', 'retreated', 'defeated', 'expired']) {
    const text = eventText({ ...won, kind, loot: { item_id: '9007199254740993', template } }, 'Дроид')
    assert.doesNotMatch(text, /Добыча|Трофейный шлем/)
  }
})
