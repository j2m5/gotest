import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { useAccount } from '../../../entities/account/context'
import { useGameActor } from '../../../entities/account/useGameActor'
import ItemCard from '../../../entities/item/ItemCard'
import LocalImage from '../../../shared/ui/LocalImage'
import { Alert, Breadcrumbs, Button } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import GameLayout from '../../character/ui/GameLayout'
import { useCombat } from '../../combat/model/context'
import { useWallet } from '../../wallet/model/context'
import { formatAmount } from '../../wallet/format'
import { merchantCatalog, purchase } from '../api'
import { canAfford, executePurchase, purchaseCommand } from '../model/purchase'

export default function Merchant() {
  const { user, roster } = useAccount()
  const { catalog } = useCharacterCatalog()
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalog}><MerchantContent key={`${user.id}:${character.id}`} accountId={user.id} characterId={character.id} /></GameLayout>
}

function MerchantContent({ accountId, characterId }: { accountId: number; characterId: number }) {
  const { current, report } = useGameActor(accountId, characterId)
  const wallet = useWallet()
  const { snapshot: combat } = useCombat()
  const [command] = useState(() => purchaseCommand(accountId, characterId))
  const state = useSyncExternalStore(command.subscribe, command.getSnapshot)
  const [data, setData] = useState<Awaited<ReturnType<typeof merchantCatalog>> | null>(null)
  const [error, setError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const alive = useRef(false)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  const reloadWallet = wallet.reload
  useEffect(() => {
    if (state.result && current()) reloadWallet()
  }, [state.result, current, reloadWallet])
  useEffect(() => {
    const controller = new AbortController()
    const valid = () => !controller.signal.aborted && current()
    merchantCatalog(accountId, characterId, controller.signal).then(value => { if (valid()) setData(value) })
      .catch(cause => { if (valid()) report(cause, setError) })
    return () => controller.abort()
  }, [accountId, characterId, attempt, current, report])
  const reload = () => { if (current()) { setData(null); setError(''); setAttempt(value => value + 1) } }
  const buy = (offer: Parameters<typeof command.run>[0]) => executePurchase(command, offer, purchase, {
    current: () => current() && alive.current,
    success: reload,
    failure: cause => report(cause, () => {}),
  })
  const inBattle = combat.current?.battle?.status === 'active'
  const blocked = state.busy || Boolean(state.pending) || inBattle || combat.loading
  return <>
    <Breadcrumbs items={[{ label: 'Главная', to: '/game' }, { label: 'Торговец' }]} />
    <h1>{data?.merchant.name ?? 'Торговец экипировкой'}</h1>
    <LocalImage className="scene-image" src={data?.merchant.image ?? '/images/scenes/merchant.jpg'} fallback="/images/scenes/merchant.jpg" alt="Лавка торговца экипировкой" width={550} height={120} />
    {data?.merchant.description && <p>{data.merchant.description}</p>}
    <p className="muted">Товары для вашего класса. Вещь можно купить заранее, до достижения требуемого уровня.</p>
    <div className="item-page__actions"><Link to="/inventory">Инвентарь</Link><Link to="/inventory">Продать вещи</Link><Button variant="secondary" onClick={reload} disabled={state.busy}>Обновить товары</Button></div>
    {wallet.error && <Alert variant="error">{wallet.error} <Button variant="secondary" onClick={wallet.reload}>Обновить баланс</Button></Alert>}
    {inBattle && <Alert variant="warning">Новые покупки доступны после завершения боя.</Alert>}
    {state.result && <Alert role="status">Покупка подтверждена. Вещь добавлена в <Link to="/inventory">инвентарь</Link>.</Alert>}
    {state.error && <Alert variant="error" role="alert">{state.error}</Alert>}
    {state.pending && <Alert variant="warning"><p>Покупка ожидает подтверждения. Проверьте её результат перед следующей покупкой.</p><Button pending={state.busy} onClick={() => void buy(null)}>Проверить покупку</Button></Alert>}
    {error ? <><Alert variant="error" role="alert">{error}</Alert><Button onClick={reload}>Повторить</Button></> : !data ? <p role="status">Загрузка товаров…</p> : data.offers.length === 0 ? <p className="muted">Сейчас нет доступных товаров.</p> : <ul className="item-list" aria-label="Товары торговца">{data.offers.map(offer => {
      const affordable = canAfford(wallet.data?.credits, offer.price_credits)
      return <li key={offer.id}><ItemCard item={offer.template}><span className="item-page__price">{formatAmount(offer.price_credits)} кредитов</span><Button disabled={blocked || !affordable} onClick={() => void buy(offer)}>{state.busy && state.pending?.offer_id === offer.id ? 'Покупка…' : !wallet.data ? 'Ожидание баланса' : !affordable ? 'Недостаточно кредитов' : 'Купить'}</Button></ItemCard></li>
    })}</ul>}
  </>
}
