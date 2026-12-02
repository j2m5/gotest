import { useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { useAccount } from '../../../entities/account/context'
import { Alert, Button, Checkbox, Input, Select } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import CatalogFeedback from '../../character/ui/CatalogFeedback'
import GameLayout from '../../character/ui/GameLayout'
import { filterPlanets, type CoreFilter, type ControlFilter } from '../model/catalog'
import { useWorldNavigation } from '../model/useWorldNavigation'
import { invasionSummary } from '../model/invasion'
import '../world.css'

export default function Galaxy() {
  const { user, roster } = useAccount()
  const catalogState = useCharacterCatalog()
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalogState.catalog}>
    <h1>Галактическая война</h1>
    <CatalogFeedback {...catalogState} />
    <GalaxyCatalog key={`${user.id}:${character.id}`} accountId={user.id} characterId={character.id} />
  </GameLayout>
}

function GalaxyCatalog({ accountId, characterId }: { accountId: number; characterId: number }) {
  const { data, error, actionError, notice, target, reload, travel } = useWorldNavigation(accountId, characterId)
  const [query, setQuery] = useState('')
  const [core, setCore] = useState<CoreFilter>('all')
  const [control, setControl] = useState<ControlFilter>('all')
  const [availableOnly, setAvailableOnly] = useState(false)

  if (error) return <>
    <Alert variant="error" role="alert">{error}</Alert>
    <Button onClick={reload}>Повторить</Button>
  </>
  if (!data) return <>{actionError && <Alert variant="error" role="alert">{actionError}</Alert>}<p role="status">Загрузка планет…</p></>
  const { planets, navigation } = data
  const { position } = navigation
  const invasion = navigation.invasion
  const summary = invasion && invasionSummary(invasion)
  const previousOrder = navigation.major_order
  const order = invasion && previousOrder?.planet_id === invasion.planet_id && previousOrder.status !== 'active' ? undefined : previousOrder
  const destinations = new Map(navigation.destinations.map(item => [item.planet_id, item]))
  const visible = filterPlanets(planets, query, core, control).filter(planet => !availableOnly || destinations.get(planet.id)?.can_travel)
  const filtered = query !== '' || core !== 'all' || control !== 'all' || availableOnly
  return <>
    {invasion && summary && <section className="world-order world-invasion" data-invasion={invasion.code} data-invasion-status={invasion.status} aria-labelledby="invasion-heading">
      <p className="muted">Вторжение · {invasion.planet_name}</p>
      <h2 id="invasion-heading">{invasion.title}</h2>
      {invasion.status === 'active' ? <>
        <p><strong>{invasion.role === 'attacker' ? 'Вы атакуете.' : 'Вы обороняете планету.'}</strong> Цель — «{invasion.target_name}» в локации «{invasion.location_name}».</p>
        <p>Победа над целью атаки даёт +1 к боевому вкладу, над целью защиты −1, минимум 0. Боевой вклад и форпосты вместе заполняют одну шкалу захвата. При {invasion.required_progress} атакующие захватывают планету. Иначе по истечении срока её удерживают защитники.</p>
        {invasion.outposts_total > 0 && <p>Все форпосты вместе дают до трети шкалы. Простой форпост весит 1, средний — 2, сложный — 3. Захват сразу добавляет его вклад. Когда защитники отбивают объект, его вклад снимается. Боевой вклад от смены контроля не меняется.</p>}
      </> : <p className="world-order-counter" role="status">{summary.outcome}</p>}
      <p className="muted">Атакующие: {invasion.attacker.name}. Защитники: {invasion.defender.name}.</p>
      <p className="world-order-counter" aria-live="polite" id="invasion-counter">{summary.counter}</p>
      <p id="invasion-breakdown">{summary.breakdown} {summary.holdings}</p>
      <progress value={invasion.progress} max={invasion.required_progress} aria-label="Общий прогресс вторжения" aria-describedby="invasion-counter invasion-breakdown" />
      <div className="world-invasion-scale"><span>0 · {invasion.defender.name}</span><span>{invasion.required_progress} · {invasion.attacker.name}</span></div>
      <p className="muted">До <time dateTime={invasion.ends_at}>{new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(invasion.ends_at))}</time></p>
      {invasion.status === 'active' && !navigation.return_required && (position.planet.id === invasion.planet_id
        ? <Link to={`/galaxy/planets/${invasion.planet_id}/locations/${invasion.location_id}`}>К цели вторжения</Link>
        : destinations.get(invasion.planet_id)?.can_travel && <Button disabled={target !== null} pending={target === invasion.planet_id} onClick={() => void travel(invasion.planet_id)}>Перелететь на {invasion.planet_name}</Button>)}
    </section>}
    {order && <section className="world-order" data-major-order={order.code} data-order-status={order.status} aria-labelledby="major-order-heading">
      <p className="muted">Главный приказ фракции</p>
      <h2 id="major-order-heading">{order.title}</h2>
      <p><strong>{order.planet_name}</strong> · {order.location_name}</p>
      <p>Победы над любым NPC в указанной локации засчитываются всей фракции.</p>
      <p className="world-order-counter" aria-live="polite">Общая цель: {order.victories} из {order.required_victories} побед</p>
      <progress value={order.victories} max={order.required_victories} aria-label="Победы фракции" />
      <p className="muted">Срок: <time dateTime={order.ends_at}>{new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(order.ends_at))}</time></p>
      <p role="status">{order.status === 'completed' ? 'Приказ выполнен. Планета захвачена вашей фракцией.'
        : order.status === 'expired' ? 'Срок истёк. Новые победы не засчитываются.' : 'Приказ выполняется'}</p>
      {order.status === 'active' && !navigation.return_required && (position.planet.id === order.planet_id
        ? <p>Вы на целевой планете. <Link to={`/galaxy/planets/${order.planet_id}/locations`}>К локациям</Link></p>
        : destinations.get(order.planet_id)?.can_travel && <Button disabled={target !== null} pending={target === order.planet_id} onClick={() => void travel(order.planet_id)}>Перелететь: {order.planet_name}</Button>)}
    </section>}
    <section className="world-position" data-planet-code={position.planet.code} aria-label="Текущее местоположение">
      <p className="muted">Текущее местоположение</p>
      <h2>{position.planet.name}</h2>
      <p>{position.location.name}</p>
      <p className="muted">Рекомендуемый уровень: {position.location.recommended_level}</p>
      <Link to={`/galaxy/planets/${position.planet.id}/locations`}>Локации планеты</Link>
      <p className="muted">Форпосты и их гарнизоны находятся в локациях планеты.</p>
    </section>
    {notice && <Alert role="status">{notice}</Alert>}
    {actionError && <Alert variant="error" role="alert">{actionError}</Alert>}
    {navigation.return_required && <Alert variant="warning">
      Доступ к этой планете закрыт. Следующее перемещение вернёт вас в столицу фракции.
      <Button disabled={target !== null} pending={target !== null} onClick={() => void travel(position.planet.id)}>Вернуться в столицу</Button>
    </Alert>}
    <div className="world-filters" role="search" aria-label="Поиск планет">
      <label className="world-search" htmlFor="planet-search">Название планеты
        <Input id="planet-search" type="search" placeholder="Например, Корускант" value={query} onChange={event => setQuery(event.target.value)} />
      </label>
      <label htmlFor="planet-core">Территория
        <Select id="planet-core" value={core} onChange={event => setCore(event.target.value as CoreFilter)}>
          <option value="all">Все миры</option>
          <option value="galactic_republic">Ядро Республики</option>
          <option value="sith_empire">Ядро Империи</option>
          <option value="outer">Вне ядра фракций</option>
        </Select>
      </label>
      <label htmlFor="planet-control">Контроль
        <Select id="planet-control" value={control} onChange={event => setControl(event.target.value as ControlFilter)}>
          <option value="all">Любая сторона</option>
          <option value="galactic_republic">Республика</option>
          <option value="sith_empire">Империя</option>
          <option value="neutral">Нейтральные</option>
        </Select>
      </label>
    </div>
    <label className="world-available"><Checkbox checked={availableOnly} onChange={event => setAvailableOnly(event.target.checked)} />Доступны для посещения</label>
    <div className="world-results">
      <p className="muted" role="status">Планеты: {visible.length} из {planets.length}</p>
      {filtered && <Button variant="ghost" onClick={() => { setQuery(''); setCore('all'); setControl('all'); setAvailableOnly(false) }}>Сбросить фильтры</Button>}
    </div>
    {visible.length === 0 && <p className="muted">{planets.length ? 'Планеты не найдены. Измените название или фильтры.' : 'Список планет пока пуст.'}</p>}
    <ul className="planet-list" aria-label="Планеты галактики">
      {visible.map(planet => <li key={planet.id} data-planet-code={planet.code}>
        <div className="planet-name"><strong>{planet.name}</strong><span className="muted" lang="en">{planet.name_en}</span></div>
        <div className="planet-affiliation">
          <span className={`planet-control planet-control--${planet.controlling_faction?.code ?? 'neutral'}`}>{planet.controlling_faction?.name ?? 'Нейтральная'}</span>
          {planet.core_faction && <span className="planet-core">Неотчуждаемое ядро</span>}
        </div>
        <div className="planet-travel">
          {planet.id === position.planet.id && !navigation.return_required ? <span className="muted">Вы здесь</span>
            : destinations.get(planet.id)?.can_travel ? <Button variant="secondary" disabled={target !== null} pending={target === planet.id} onClick={() => void travel(planet.id)}>{target === planet.id ? 'Перелёт…' : 'Переместиться'}</Button>
              : <span className="muted">{destinations.get(planet.id)?.reason === 'locations_unavailable' ? 'Локации недоступны' : planet.core_faction ? 'Требуется вторжение' : 'Требуется вторжение или главный приказ'}</span>}
        </div>
      </li>)}
    </ul>
  </>
}
