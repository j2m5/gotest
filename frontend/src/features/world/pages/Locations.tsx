import { Link, Navigate, useLocation, useNavigate, useParams } from 'react-router-dom'
import { useCallback, useState } from 'react'
import { useAccount } from '../../../entities/account/context'
import { Alert, Breadcrumbs, Button, ButtonLink } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import CatalogFeedback from '../../character/ui/CatalogFeedback'
import GameLayout from '../../character/ui/GameLayout'
import LocationNPCs from '../../npc/ui/LocationNPCs'
import { useLocations } from '../model/useLocations'
import { useOutposts } from '../model/useOutposts'
import OutpostCard from '../ui/OutpostCard'
import { useCombat } from '../../combat/model/context'
import { useCharacterResources } from '../../../entities/character/useCharacterResources'
import '../world.css'

function routeID(value: string | undefined) {
  if (!value || !/^[1-9]\d*$/.test(value)) return null
  const id = Number(value)
  return Number.isSafeInteger(id) && id <= 2147483647 ? id : null
}

export default function Locations() {
  const { user, roster } = useAccount()
  const catalogState = useCharacterCatalog()
  const params = useParams()
  const planetId = routeID(params.planetId)
  const locationId = routeID(params.locationId)
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalogState.catalog}>
    <CatalogFeedback {...catalogState} />
    {!planetId || (params.locationId !== undefined && !locationId)
      ? <><h1>Локация не найдена</h1><Link to="/galaxy">К галактике</Link></>
      : <LocationContent key={`${user.id}:${character.id}:${planetId}:${locationId}`} accountId={user.id} characterId={character.id} factionId={character.faction_id} planetId={planetId} locationId={locationId} />}
  </GameLayout>
}

function LocationContent({ accountId, characterId, factionId, planetId, locationId }: { accountId: number; characterId: number; factionId: number; planetId: number; locationId: number | null }) {
  const { data, error, actionError, target, reload, move } = useLocations(accountId, characterId, planetId)
  const [npcRevision, setNPCRevision] = useState(0)
  const contextChanged = useCallback(() => { setNPCRevision(value => value + 1); reload() }, [reload])
  const outposts = useOutposts(accountId, characterId, planetId, contextChanged)
  const { snapshot: combat } = useCombat()
  const resources = useCharacterResources(combat.character ?? undefined)
  const navigate = useNavigate()
  const route = useLocation()
  const listPath = `/galaxy/planets/${planetId}/locations`
  const enter = async (id: number) => {
    const result = await move(id)
    if (result) navigate(`/galaxy/planets/${result.position.planet.id}/locations/${result.position.location.id}`, { replace: locationId === result.position.location.id, state: { returnedHome: result.returned_home } })
  }
  if (error) return <><h1>Локации планеты</h1><Alert variant="error">{error}</Alert><div className="location-actions"><Button onClick={reload}>Повторить</Button><Link to="/galaxy">К галактике</Link></div></>
  if (!data) return <><h1>Локации планеты</h1>{actionError && <Alert variant="error">{actionError}</Alert>}<p role="status">Загрузка локаций…</p></>
  const selected = locationId === null ? null : data.locations.find(item => item.id === locationId)
  if (locationId !== null && !selected) return <><h1>Локация не найдена</h1><Alert variant="error">На этой планете такой локации нет.</Alert><Link to={listPath}>Локации планеты</Link></>
  const here = selected?.id === data.position.location.id
  const strikeBlocked = !!outposts.error || !!outposts.action.pending || !!combat.error || !combat.current || combat.pending !== null || combat.unconfirmed || !!combat.current.battle || resources.hp <= 0 || resources.mp < 5 || target !== null || data.return_required
  return <div className="world-locations" aria-busy={target !== null}>
    <h1>{selected ? selected.name : data.position.planet.name}</h1>
    <Breadcrumbs aria-label="Навигация по миру" items={[
      { label: 'К галактике', to: '/galaxy' },
      { label: 'Локации планеты', to: selected ? listPath : undefined },
      ...(selected ? [{ label: selected.name }] : []),
    ]} />
    {route.state?.returnedHome === true && <Alert>Доступ к прежней планете закрыт. Вы вернулись в столицу своей фракции.</Alert>}
    <p className="location-current" data-current-location-id={data.position.location.id}>Вы находитесь: <strong>{data.position.location.name}</strong></p>
    {actionError && <Alert variant="error">{actionError}</Alert>}
    {data.return_required && <Alert variant="warning">Доступ к планете закрыт. Вернитесь в столицу через экран галактики.</Alert>}
    {outposts.error && <Alert variant="error">{outposts.error} <Button variant="ghost" onClick={() => void outposts.reload()}>Обновить форпосты</Button></Alert>}
    {outposts.action.error && <Alert variant="error">{outposts.action.error}</Alert>}
    {outposts.action.pending && !outposts.action.busy && <Alert variant="warning">Результат предыдущего удара не подтверждён. <Button onClick={() => void outposts.strike(null)}>Проверить результат удара</Button></Alert>}
    {outposts.action.result && <Alert role="status" variant={outposts.action.result.captured ? 'success' : 'info'}>
      {outposts.action.result.replayed ? 'Результат прежнего удара. ' : ''}Урон укреплению: {outposts.action.result.damage}. Ответный урон: {outposts.action.result.return_damage}.
      {outposts.action.result.captured && ' Форпост захвачен. Награда за участие доставляется автоматически.'}
    </Alert>}
    {!outposts.data && !outposts.error && <p role="status">Загрузка форпостов…</p>}
    {selected ? <section className="location-detail">
      <p className="muted">{data.position.planet.name} · Рекомендуемый уровень: {selected.recommended_level}</p>
      <p>{selected.description}</p>
      {outposts.data?.outposts.filter(item => item.location_id === selected.id).map(item => <OutpostCard key={item.id} outpost={item} friendly={item.owner?.id === factionId} here={here && !data.return_required} blocked={strikeBlocked} busy={outposts.action.busy && outposts.action.pending?.outpost_id === item.id} onStrike={value => void outposts.strike(value)} />)}
      {!here && !data.return_required && <><p className="muted">Перейдите в локацию, чтобы увидеть противников.</p><Button className="location-enter" disabled={target !== null} pending={target === selected.id} onClick={() => void enter(selected.id)}>Перейти в локацию</Button></>}
      {here && !data.return_required && target === null && <LocationNPCs key={`${accountId}:${characterId}:${selected.id}:${npcRevision}`} accountId={accountId} characterId={characterId} locationId={selected.id} onContextChanged={reload} />}
    </section> : <>
      <p className="muted">Рекомендуемый уровень показывает сложность. Посещать локации можно на любом уровне.</p>
      <ul className="location-list" aria-label="Локации планеты">{data.locations.map(item => <li key={item.id} data-location-id={item.id}>
        <h2><Link className="location-title" to={`${listPath}/${item.id}`}>{item.name}</Link></h2>
        <p className="location-level muted">Рекомендуемый уровень: {item.recommended_level}</p>
        <p>{item.description}</p>
        {outposts.data?.outposts.filter(post => post.location_id === item.id).map(post => <OutpostCard key={post.id} outpost={post} />)}
        <div className="location-actions">{item.id === data.position.location.id
          ? <><span className="muted">Вы здесь</span><ButtonLink variant="secondary" to={`${listPath}/${item.id}`}>Открыть</ButtonLink></>
          : !data.return_required && <Button disabled={target !== null} pending={target === item.id} onClick={() => void enter(item.id)}>Перейти</Button>}</div>
      </li>)}</ul>
    </>}
  </div>
}
