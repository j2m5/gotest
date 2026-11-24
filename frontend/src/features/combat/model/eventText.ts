import type { BattleEvent } from './types'
import { formatAmount } from '../../wallet/format.ts'
import { attackTypeLabels } from '../../../entities/character/attackType.ts'

export function achievementText(achievement: NonNullable<BattleEvent['achievement']>) {
  return `Получено достижение «${achievement.name}». Монеты картеля +${formatAmount(achievement.cartel_coins)}.`
}

function attackOutcome(event: BattleEvent) {
  const player = event.kind === 'player_ability'
  switch (event.outcome) {
    case 'miss': return player ? ' Вы промахнулись.' : ' Противник промахнулся.'
    case 'dodged': return player ? ' Противник уклонился.' : ' Вы уклонились.'
    case 'critical': return ' Критический удар.'
    case 'shielded': return ` ${player ? 'Щит противника' : 'Ваш щит'} поглотил ${event.absorbed === undefined ? 'удар' : `${event.absorbed} урона`}.`
    default: return ''
  }
}

export function eventText(event: BattleEvent, name: string) {
  const type = event.attack_type ? ` Тип: ${attackTypeLabels[event.attack_type]}.` : ''
  switch (event.kind) {
    case 'started': return `Начался бой: ${name}.`
    case 'npc_ability': return `${name}: ${event.ability_name}.${type}${attackOutcome(event)} Вы получили ${event.damage} урона.`
    case 'player_ability': return `Вы: ${event.ability_name}.${type}${attackOutcome(event)}${event.damage || event.outcome ? ` Урон: ${event.damage}.` : ''}${event.healing_critical ? ' Критическое лечение.' : ''}${event.healing || event.healing_critical ? ` Восстановлено здоровья: ${event.healing}.` : ''}`
    case 'won': return `Победа! Опыт: +${formatAmount(event.experience)}, кредиты: +${formatAmount(event.credits)}.${event.loot ? ` Добыча: ${event.loot.template.name}.` : ''}${event.achievement ? ` ${achievementText(event.achievement)}` : ''}`
    case 'retreated': return 'Вы отступили. Противник восстановил здоровье.'
    case 'defeated': return 'Поражение. Здоровье продолжает восстанавливаться.'
    case 'expired': return 'Время боя истекло. Противник снова доступен.'
  }
}
