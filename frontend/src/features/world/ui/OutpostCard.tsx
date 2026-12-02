import type { components } from '../../../shared/api/schema'
import { Button, ResourceMeter } from '../../../shared/ui/kit'

const difficulties = { easy: 'Простой', medium: 'Средний', hard: 'Сложный' }
type Outpost = components['schemas']['Outpost']

function strikeUnavailable(outpost: Outpost, friendly: boolean, here: boolean) {
  if (friendly) return 'Форпост контролирует ваша фракция.'
  if (!outpost.assault_key) return 'Штурм откроется во время операции на планете.'
  if (!here) return 'Для штурма перейдите в эту локацию.'
  return 'Удар по укреплению сейчас недоступен.'
}

export default function OutpostCard({ outpost, friendly = false, here = false, blocked = false, busy = false, onStrike }: {
  outpost: Outpost; friendly?: boolean; here?: boolean; blocked?: boolean; busy?: boolean; onStrike?: (target: Outpost) => void
}) {
  return <article className="outpost-card" data-outpost-id={outpost.id} data-outpost-attackable={outpost.can_attack}>
    <div className="outpost-heading"><h3>{outpost.name}</h3><span className="muted">{difficulties[outpost.difficulty]}</span></div>
    <p className={`planet-control--${outpost.owner?.code ?? 'neutral'}`}>Контроль: {outpost.owner?.name ?? 'Нейтральный'}</p>
    <ResourceMeter label="Прочность форпоста" value={outpost.hp} max={outpost.max_hp} kind="health" />
    <p>Гарнизон: {outpost.guards_left} / {outpost.guard_count}</p>
    <p className="muted">За участие в захвате: {outpost.capture_experience} опыта · {outpost.capture_credits} кредитов.</p>
    {onStrike && (here && outpost.can_attack && outpost.assault_key
      ? <><p className="muted">Удар стоит 5 энергии. Каждый оставшийся страж наносит 3 ед. ответного урона. Стражей можно победить по одному.</p><Button data-strike-outpost={outpost.id} disabled={blocked || busy} pending={busy} onClick={() => onStrike(outpost)}>Ударить по укреплению</Button></>
      : <p className="muted">{strikeUnavailable(outpost, friendly, here)}</p>)}
  </article>
}
