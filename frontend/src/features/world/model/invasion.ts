import type { components } from '../../../shared/api/schema'

type Invasion = components['schemas']['WorldInvasion']

// Truncation preserves meaningful hundredths without rounding an active score to victory.
const numberFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2, roundingMode: 'floor' })

export function invasionSummary(invasion: Invasion) {
  const format = (value: number) => numberFormat.format(value)
  const cap = invasion.combat_progress + invasion.outpost_progress > invasion.required_progress
    ? ` В шкалу засчитывается не более ${format(invasion.required_progress)}.` : ''
  return {
    counter: `Захват — ${format(invasion.progress)} из ${format(invasion.required_progress)}`,
    breakdown: `Боевой вклад: ${format(invasion.combat_progress)}. Форпосты: ${format(invasion.outpost_progress)}.${cap}`,
    holdings: invasion.outposts_total > 0
      ? `Форпосты атакующих: ${invasion.outposts_held} из ${invasion.outposts_total}.`
      : invasion.status === 'active' ? 'В этом вторжении форпосты пока не участвуют.'
        : 'В этой операции форпосты не участвовали.',
    outcome: invasion.status === 'captured'
      ? `${invasion.attacker.name} захватила планету.`
      : invasion.status === 'repelled' ? `${invasion.defender.name} удержала планету.` : undefined,
  }
}
