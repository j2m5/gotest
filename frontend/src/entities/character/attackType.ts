import type { components } from '../../shared/api/schema'

export const attackTypeLabels: Record<components['schemas']['AttackType'], string> = {
  melee: 'Ближний бой', ranged: 'Дальний бой', force: 'Сила', tech: 'Технологии',
}
