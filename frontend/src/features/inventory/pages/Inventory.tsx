import { useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import type { components } from '../../../shared/api/schema'
import { useAccount } from '../../../entities/account/context'
import ItemCard from '../../../entities/item/ItemCard'
import { Alert, Breadcrumbs, Button, Select } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import GameLayout from '../../character/ui/GameLayout'
import { useInventory } from '../model/useInventory'
import { useCombat } from '../../combat/model/context'
import { equipChoices } from '../../equipment/model/session'
import { useEquipment } from '../../equipment/model/useEquipment'
import { useSale } from '../../merchant/model/useSale'
import SaleAction from '../../merchant/ui/SaleAction'
import { formatAmount } from '../../wallet/format'
import '../../equipment/equipment.css'

export default function Inventory() {
  const { user, roster } = useAccount()
  const { catalog } = useCharacterCatalog()
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalog}><InventoryContent key={`${user.id}:${character.id}`} accountId={user.id} characterId={character.id} classId={character.class_id} level={character.level} /></GameLayout>
}
function InventoryContent({ accountId, characterId, classId, level }: { accountId: number; characterId: number; classId: number; level: number }) {
  const { data, error, moreError, morePending, reload, loadMore } = useInventory(accountId, characterId)
  const gear = useEquipment(accountId, characterId, reload)
  const sale = useSale(accountId, characterId, reload)
  const { snapshot: combat } = useCombat()
  const inBattle = combat.current?.battle?.status === 'active'
  const blocked = gear.busy || gear.loading || !gear.data || combat.loading || inBattle || sale.busy || Boolean(sale.pending)
  const refresh = () => { reload(); void gear.reload() }
  return <>
    <Breadcrumbs items={[{ label: 'Главная', to: '/game' }, { label: 'Инвентарь' }]} />
    <h1>Инвентарь</h1>
    <p className="muted">Личные вещи вашего персонажа. Надетые вещи остаются в инвентаре.</p>
    <div className="item-page__actions"><Link to="/equipment">Экипировка</Link><Link to="/merchant">К торговцу</Link><Button variant="secondary" disabled={gear.busy} onClick={refresh}>Обновить инвентарь</Button></div>
    {inBattle && <Alert variant="warning">Менять экипировку и продавать вещи можно после завершения боя.</Alert>}
    {gear.message && <Alert role="status">{gear.message}</Alert>}
    {gear.error && <Alert variant="error" role="alert">{gear.error}</Alert>}
    {sale.result && <Alert role="status">Продажа подтверждена. Получено {formatAmount(sale.result.price_credits)} кредитов.</Alert>}
    {sale.error && <Alert variant="error" role="alert">{sale.error}</Alert>}
    {sale.pending && <Alert variant="warning"><p>Продажа за {formatAmount(sale.pending.expected_price)} кредитов ожидает подтверждения. Проверьте результат перед следующей продажей.</p><Button pending={sale.busy} onClick={() => void sale.run(null)}>Проверить продажу</Button></Alert>}
    {error ? <><Alert variant="error" role="alert">{error}</Alert><Button onClick={refresh}>Повторить</Button></> : !data ? <p role="status">Загрузка инвентаря…</p> : data.items.length === 0 ? <p className="muted">Инвентарь пока пуст. Получайте добычу за победы над NPC или покупайте вещи у <Link to="/merchant">торговца</Link>.</p> : <ul className="item-list" aria-label="Вещи персонажа">{data.items.map(item => {
      const equippedSlot = gear.data ? gear.data.slots.find(slot => slot.item?.id === item.id) : undefined
      const isEquipped = gear.data ? Boolean(equippedSlot) : Boolean(item.equipped_slot)
      const reason = item.template.class_id !== classId ? 'Предмет другого класса' : item.template.required_level > level ? `Требуется уровень ${item.template.required_level}` : ''
      return <li key={item.id} data-item-id={item.id}><ItemCard item={item.template}>
        {isEquipped ? <><span>Надето{equippedSlot ? `: ${equippedSlot.name}` : ''}</span><Link to="/equipment">Снять в экипировке</Link></> : <EquipAction item={item} slots={gear.data?.slots ?? []} disabled={blocked || Boolean(reason)} reason={reason || (inBattle ? 'Недоступно во время боя' : '')} change={gear.change} />}
        {!isEquipped && <SaleAction item={item} disabled={blocked} sell={sale.run} />}
      </ItemCard></li>
    })}</ul>}
    {moreError && <Alert variant="error" role="alert">{moreError}</Alert>}
    {data?.next_cursor && <Button variant="secondary" pending={morePending} disabled={gear.busy} onClick={() => void loadMore()}>{moreError ? 'Повторить загрузку' : 'Показать ещё'}</Button>}
  </>
}

function EquipAction({ item, slots, disabled, reason, change }: {
  item: components['schemas']['InventoryItem']; slots: components['schemas']['EquipmentSlot'][]; disabled: boolean; reason: string
  change(slot: components['schemas']['EquipmentSlotCode'], itemId: string | null): Promise<void>
}) {
  const [selected, setSelected] = useState('')
  const choices = equipChoices(slots, item.template.slot)
  const slot = choices.length === 1 ? choices[0] : choices.find(candidate => candidate.code === selected)
  return <div className="equipment-choice">
    {choices.length > 1 && <label>Заменить слот <Select value={slot?.code ?? ''} onChange={event => setSelected(event.target.value)} disabled={disabled} aria-label={`Слот для ${item.template.name}`}>
      <option value="">Выберите слот</option>{choices.map(candidate => <option key={candidate.code} value={candidate.code}>{candidate.name}{candidate.item ? ` — ${candidate.item.template.name}` : ''}</option>)}
    </Select></label>}
    {choices.length === 1 && choices[0].item && <span className="muted">Заменит: {choices[0].item.template.name}</span>}
    <Button disabled={disabled || !slot} onClick={() => { if (slot) void change(slot.code, item.id) }}>Надеть</Button>
    {reason && <span className="muted">{reason}</span>}
  </div>
}
