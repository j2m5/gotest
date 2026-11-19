import { Link, Navigate } from 'react-router-dom'
import { useAccount } from '../../../entities/account/context'
import ItemCard from '../../../entities/item/ItemCard'
import { Alert, Breadcrumbs, Button } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import GameLayout from '../../character/ui/GameLayout'
import { useCombat } from '../../combat/model/context'
import { useEquipment } from '../model/useEquipment'
import AttributePanel from '../ui/AttributePanel'
import '../equipment.css'

export default function Equipment() {
  const { user, roster } = useAccount()
  const { catalog } = useCharacterCatalog()
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalog}><EquipmentContent key={`${user.id}:${character.id}`} accountId={user.id} characterId={character.id} /></GameLayout>
}
function EquipmentContent({ accountId, characterId }: { accountId: number; characterId: number }) {
  const state = useEquipment(accountId, characterId)
  const { snapshot: combat } = useCombat()
  const inBattle = combat.current?.battle?.status === 'active'
  const blocked = state.busy || state.loading || combat.loading || inBattle
  return <>
    <Breadcrumbs items={[{ label: 'Главная', to: '/game' }, { label: 'Экипировка' }]} />
    <h1>Экипировка</h1>
    <div className="item-page__actions"><Link to="/inventory">Надеть вещи из инвентаря</Link><Link to="/profile">Профиль</Link><Button variant="secondary" disabled={state.busy} onClick={() => void state.reload()}>Обновить</Button></div>
    {inBattle && <Alert variant="warning">Изменить экипировку можно после завершения боя.</Alert>}
    {state.message && <Alert role="status">{state.message}</Alert>}
    {state.error && <Alert variant="error" role="alert">{state.error}</Alert>}
    {state.loading && <p role="status">Загрузка экипировки…</p>}
    {state.data && <><AttributePanel attributes={state.data.attributes} /><ul className="equipment-slots" aria-label="Слоты экипировки">{state.data.slots.map(slot => <li key={slot.code} data-equipment-slot={slot.code} className={slot.item ? '' : 'equipment-slot--empty'}>
      <h2 className="equipment-slot__name">{slot.name}</h2>
      {slot.item ? <ItemCard item={slot.item.template}><span>Надето</span><Button variant="secondary" disabled={blocked} onClick={() => void state.change(slot.code, null)}>Снять</Button></ItemCard> : <span className="muted">Пусто</span>}
    </li>)}</ul></>}
  </>
}
