import type { ReactNode } from 'react'
import type { components } from '../../shared/api/schema'
import LocalImage from '../../shared/ui/LocalImage'
import './item.css'

type Template = components['schemas']['ItemTemplate']
const qualities: Record<Template['quality'], string> = { standard: 'Обычное', premium: 'Премиальное', prototype: 'Прототип', artifact: 'Артефакт', legendary: 'Легендарное' }
const slots: Record<Template['slot'], string> = { head: 'Голова', chest: 'Нагрудник', wrists: 'Наручи', hands: 'Перчатки', waist: 'Пояс', legs: 'Поножи', feet: 'Сапоги', main_hand: 'Основная рука', off_hand: 'Вторая рука', ear: 'Ухо', implant: 'Имплант', relic: 'Реликвия' }
const stats: Record<keyof Template['stats'], string> = { mastery: 'Мастерство', endurance: 'Выносливость', power: 'Мощь', force_tech_power: 'Сила / техномощь', accuracy: 'Точность', alacrity: 'Скорость', critical: 'Критический удар', defense: 'Уклонение', shield: 'Щит', absorption: 'Поглощение', armor_rating: 'Броня' }

export default function ItemCard({ item, children }: { item: Template; children?: ReactNode }) {
  return <article className={`item-card item-card--${item.quality}`}>
    <div className="item-card__heading">
      <LocalImage src={item.icon} alt="" width={64} height={64} className="item-card__icon" />
      <div><h2>{item.name}</h2><p className="item-card__quality">{qualities[item.quality]}</p><p className="muted">{slots[item.slot]} · Требуемый уровень: {item.required_level}</p></div>
    </div>
    {item.description && <p className="item-card__description">{item.description}</p>}
    <dl className="item-card__stats">
      {(item.weapon_damage > 0 || item.slot === 'main_hand') && <div data-weapon-damage><dt>Урон оружия</dt><dd>{item.weapon_damage}</dd></div>}
      {(Object.keys(stats) as (keyof Template['stats'])[]).filter(key => item.stats[key] !== 0).map(key => <div key={key}><dt>{stats[key]}</dt><dd>{item.stats[key]}</dd></div>)}
    </dl>
    {children && <div className="item-card__actions">{children}</div>}
  </article>
}
