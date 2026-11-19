import type { components } from '../../../shared/api/schema'
import '../equipment.css'

const primary = { mastery: 'Мастерство', endurance: 'Выносливость', power: 'Мощь', armor_rating: 'Броня' } as const
const secondary = [
  { key: 'accuracy_percent', rating: 'accuracy', label: 'Точность' },
  { key: 'critical_chance', rating: 'critical', label: 'Шанс критического эффекта' },
  { key: 'critical_bonus', rating: 'critical', label: 'Дополнительный критический урон и лечение' },
  { key: 'defense_chance', rating: 'defense', label: 'Шанс уклонения' },
  { key: 'shield_chance', rating: 'shield', label: 'Шанс щита' },
  { key: 'absorption_percent', rating: 'absorption', label: 'Поглощение щитом' },
] as const
const percent = (value: number) => value.toLocaleString('ru-RU', { maximumFractionDigits: 2 })

export default function AttributePanel({ attributes }: { attributes: components['schemas']['AttributeSummary'] }) {
  return <section aria-label="Характеристики экипировки">
    <h2>Характеристики</h2>
    <dl className="character-stats">{(Object.keys(primary) as (keyof typeof primary)[]).map(key => <div key={key}>
      <dt>{primary[key]}</dt><dd>{attributes.total[key]} <small className="muted">({attributes.base[key]} + {attributes.equipment[key]} от вещей)</small></dd>
    </div>)}
      <div><dt>Бонус урона</dt><dd>+{attributes.damage_bonus}</dd></div>
      <div><dt>Бонус лечения</dt><dd>+{attributes.healing_bonus}</dd></div>
      <div><dt>Снижение урона бронёй</dt><dd>{percent(attributes.armor_reduction)}%</dd></div>
    </dl>
    <h3>Вторичные характеристики</h3>
    <dl className="character-stats secondary-stats" aria-label="Вторичные боевые характеристики">
      {secondary.map(({ key, rating, label }) => <div key={key} data-secondary-stat={key}>
        <dt>{label}</dt><dd>{key === 'critical_bonus' ? '+' : ''}{percent(attributes.secondary[key])}%
          <small className="muted">Рейтинг: {attributes.total[rating]} ({attributes.base[rating]} + {attributes.equipment[rating]} от вещей)</small>
        </dd>
      </div>)}
    </dl>
    <p className="muted">Точность выше 100% снижает шанс уклонения противника. Шанс критического эффекта также растёт от мастерства.</p>
  </section>
}
