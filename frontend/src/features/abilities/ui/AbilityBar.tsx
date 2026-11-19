import { Button } from '../../../shared/ui/kit'
import LocalImage from '../../../shared/ui/LocalImage'
import type { AbilityAction } from '../model/readiness'
import { attackTypeLabels } from '../../../entities/character/attackType'
import '../abilities.css'

const seconds = new Intl.NumberFormat('ru-RU')

// The adapter supplies projected actions; the bar does not know combat targets.
export default function AbilityBar({ actions, onUse }: { actions: AbilityAction[]; onUse: (id: number) => void }) {
  return <div className="ability-bar" role="group" aria-label="Умения персонажа">
    {actions.map(action => {
      const type = attackTypeLabels[action.attackType]
      const cost = `Энергия: ${action.cost}`
      const cooldown = `Откат: ${seconds.format(action.cooldownMs / 1000)} с`
      const details = [
        type, action.damage > 0 && `Базовый урон: ${action.damage}`,
        action.heal > 0 && `Базовое лечение: ${action.heal}`, cost, cooldown, action.label,
      ].filter(Boolean).join('. ')
      return <Button key={action.id} className="ability-button" variant="secondary" data-ability-id={action.id}
        aria-disabled={!action.ready} onClick={() => { if (action.ready) onUse(action.id) }}
        aria-label={`${action.name}. ${details}`} title={`${action.description}\n${details}`}>
        <span className="ability-icon"><LocalImage src={action.icon} alt="" width={34} height={34} />
          <span className="ability-cooldown-shade" aria-hidden="true" style={{ height: `${action.cooldownFraction * 100}%` }} /></span>
        <span className="ability-copy"><strong>{action.name}</strong>
          <span data-attack-type={action.attackType}>{type}</span><span>{cost}</span><span>{cooldown}</span>
        </span>
        <span className="ability-readiness" aria-hidden="true">{action.label}</span>
      </Button>
    })}
  </div>
}
