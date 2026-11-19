import assert from 'node:assert/strict'
import test from 'node:test'
import { eventText } from '../../frontend/src/features/combat/model/eventText.ts'

const ability = (kind, fields = {}) => ({ sequence: 2, occurred_at: '2026-11-16T10:00:00Z', kind, ability_name: 'Удар', damage: 0, healing: 0, experience: '0', credits: '0', ...fields })

test('typed combat events show readable attack types while old events keep their text', () => {
  for (const [attack_type, label] of [['melee', 'Ближний бой'], ['ranged', 'Дальний бой'], ['force', 'Сила'], ['tech', 'Технологии']]) {
    assert.match(eventText(ability('player_ability', { attack_type, damage: 8 }), 'Дроид'), new RegExp(label))
    assert.match(eventText(ability('npc_ability', { attack_type, damage: 8 }), 'Дроид'), new RegExp(label))
  }
})

test('legacy combat events preserve text when secondary fields are absent', () => {
  assert.equal(eventText(ability('npc_ability', { damage: 12 }), 'Дроид'), 'Дроид: Удар. Вы получили 12 урона.')
  assert.equal(eventText(ability('player_ability', { damage: 8, healing: 4 }), 'Дроид'), 'Вы: Удар. Урон: 8. Восстановлено здоровья: 4.')
  assert.equal(eventText(ability('player_ability'), 'Дроид'), 'Вы: Удар.')
  assert.equal(eventText(ability('started'), 'Дроид'), 'Начался бой: Дроид.')
  assert.equal(eventText(ability('won', { experience: '12', credits: '8' }), 'Дроид'), 'Победа! Опыт: +12, кредиты: +8.')
})

test('player and NPC misses identify the attacker even with zero damage', () => {
  assert.match(eventText(ability('player_ability', { outcome: 'miss' }), 'Дроид'), /Вы промахнулись/)
  assert.match(eventText(ability('npc_ability', { outcome: 'miss' }), 'Дроид'), /Противник промахнулся/)
})

test('dodge messages identify the defender rather than the attacker', () => {
  assert.match(eventText(ability('player_ability', { outcome: 'dodged' }), 'Дроид'), /Противник уклонился/)
  assert.match(eventText(ability('npc_ability', { outcome: 'dodged' }), 'Дроид'), /Вы уклонились/)
})

test('critical attacks retain actual damage for both actors, including zero', () => {
  const player = eventText(ability('player_ability', { outcome: 'critical', damage: 7 }), 'Дроид')
  assert.match(player, /^Вы: Удар\./)
  assert.match(player, /Критический удар/)
  assert.match(player, /Урон: 7\./)
  const npc = eventText(ability('npc_ability', { outcome: 'critical' }), 'Дроид')
  assert.match(npc, /^Дроид: Удар\./)
  assert.match(npc, /Критический удар/)
  assert.match(npc, /Вы получили 0 урона/)
})

test('shield messages identify whose shield absorbed damage and preserve actual damage', () => {
  const player = eventText(ability('player_ability', { outcome: 'shielded', absorbed: 6, damage: 4 }), 'Дроид')
  assert.match(player, /Щит противника/)
  assert.match(player, /поглотил 6 урона/)
  assert.match(player, /Урон: 4\./)
  const npc = eventText(ability('npc_ability', { outcome: 'shielded', absorbed: 10 }), 'Дроид')
  assert.match(npc, /Ваш щит поглотил 10 урона/)
  assert.match(npc, /Вы получили 0 урона/)
})

test('shield outcomes remain visible without an absorption amount or with zero absorbed', () => {
  const unknown = eventText(ability('player_ability', { outcome: 'shielded' }), 'Дроид')
  assert.match(unknown, /Щит противника поглотил удар/)
  assert.match(unknown, /Урон: 0\./)
  assert.doesNotMatch(unknown, /undefined|NaN/)
  assert.match(eventText(ability('npc_ability', { outcome: 'shielded', absorbed: 0 }), 'Дроид'), /Ваш щит поглотил 0 урона/)
})

test('critical healing is independent of attack outcome and shows actual healing at zero', () => {
  const healing = eventText(ability('player_ability', { healing: 3, healing_critical: true }), 'Дроид')
  assert.match(healing, /Критическое лечение/)
  assert.match(healing, /Восстановлено здоровья: 3\./)
  assert.doesNotMatch(healing, /Критический удар/)
  const mixed = eventText(ability('player_ability', { outcome: 'miss', healing_critical: true }), 'Дроид')
  assert.match(mixed, /Вы промахнулись/)
  assert.match(mixed, /Критическое лечение/)
  assert.match(mixed, /Восстановлено здоровья: 0\./)
})

test('ordinary new hits show actual zero damage without inventing secondary outcomes', () => {
  const text = eventText(ability('player_ability', { outcome: 'hit', healing_critical: false }), 'Дроид')
  assert.match(text, /Урон: 0\./)
  assert.doesNotMatch(text, /Критическ|щит|промах|уклонил/i)
})
