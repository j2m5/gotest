import { useEffect, useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router-dom'
import { useAccount } from '../../../entities/account/context'
import { Alert, Breadcrumbs, Button } from '../../../shared/ui/kit'
import { useCharacterCatalog } from '../../character/model/useCharacterCatalog'
import GameLayout from '../../character/ui/GameLayout'
import { useWorkshop } from '../model/useWorkshop'
import { discoveryLabel, duration, secondsLeft, type Workshop } from '../model/workshop'
import Recipes from '../ui/Recipes'
import Trainer from '../ui/Trainer'
import '../workshop.css'

const tabs = { recipes: 'Рецепты', missions: 'Миссии', materials: 'Материалы', trainer: 'Тренер' } as const
const crumbs = [{ label: 'Главная', to: '/game' }, { label: 'Ремесло' }]
export default function Crafting() {
  const { user, roster } = useAccount()
  const { catalog } = useCharacterCatalog()
  const [params] = useSearchParams()
  const before = params.get('before') ?? undefined
  const character = roster?.characters.find(c => c.id === roster.active_character_id)
  if (!user || !character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalog}><WorkshopContents key={`${user.id}:${character.id}:${before ?? ''}`}
    accountId={user.id} characterId={character.id} classId={character.class_id} before={before}
    classNames={new Map(catalog?.classes.map(c => [c.id, c.name]))} /></GameLayout>
}
type Props = { accountId: number; characterId: number; classId: number; classNames: Map<number,string>; before?: string }
function WorkshopContents({ accountId, characterId, classId, classNames, before }: Props) {
  const { data, deadline, readError, failure, message, sending, pending, submit, reload } = useWorkshop(accountId, characterId, before)
  const [params] = useSearchParams()
  const requested = params.get('tab')
  const tab = requested && Object.hasOwn(tabs, requested) ? requested : 'trainer'
  const locked = sending || !!pending || !!readError
  return <div data-craft-character={characterId}>
    <Breadcrumbs items={crumbs} /><h1>Ремесло</h1>
    {readError && <Alert variant="error">{readError} <Button variant="ghost" onClick={() => void reload()}>Обновить</Button></Alert>}
    {failure && <Alert variant="error">{failure}</Alert>}
    {pending && !sending && <Alert variant="warning">Операция ожидает подтверждения. <Button onClick={() => void submit()}>Проверить результат</Button></Alert>}
    {message && <Alert variant="success">{message}</Alert>}
    {data ? <>
      {data.active && <div className="craft-active" data-craft-active><strong>{data.active.name}</strong>
        {deadline !== null && <span>Осталось <Countdown key={deadline} deadline={deadline} /></span>}
        <p>Пока персонаж занят, бой с противником и штурм форпоста недоступны.</p></div>}
      {data.in_battle && <Alert variant="warning">Сбор и изготовление доступны после окончания боя.</Alert>}
      <nav className="social-tabs craft-tabs" aria-label="Разделы ремесла">
        {Object.entries(tabs).map(([id,label]) => <Link key={id} to={`?tab=${id}`} data-craft-tab={id} aria-current={tab === id ? 'page' : undefined}
          >{label}</Link>)}
      </nav>
      {tab === 'trainer' && <Trainer data={data} disabled={locked} act={action => void submit(action)} />}
      {tab === 'missions' && <section aria-label="Ресурсные миссии">
        {data.missions.some(m => m.discovery) && <p>У миссий одного грейда общий счётчик попыток найти улучшенную схему.</p>}
        {data.missions.length ? <ul className="craft-list">{data.missions.map(m => {
        const material = data.materials.find(s => s.id === m.material_id)
        const profession = data.professions.find(p => p.id === m.profession_id)
        const affordable = BigInt(data.credits) >= BigInt(m.price_credits)
        return <li key={m.id}><div><strong>{m.name}</strong><p>{profession?.name} · Грейд {m.grade} · Навык {m.min_skill}</p>
          <p>{material?.name} × {m.min_yield}–{m.max_yield} · {duration(m.duration_seconds)} · {m.price_credits} кр.</p>
          {m.discovery && <p className="craft-discovery">{discoveryLabel(m.discovery)}</p>}</div>
          <Button data-start-mission={material?.name} disabled={locked || !!data.active || data.in_battle || !affordable || (profession?.skill ?? 0) < m.min_skill}
            onClick={() => void submit({ endpoint: 'start', body: { kind: 'mission', target_id: m.id, expected_price: m.price_credits } })}>
            {affordable ? 'Отправиться' : 'Недостаточно кредитов'}</Button></li>
      })}</ul> : <p>Изучите у тренера одну из ресурсных профессий, чтобы открыть миссии.</p>}</section>}
      {tab === 'recipes' && <Recipes data={data} classId={classId} classNames={classNames} blocked={locked || !!data.active || data.in_battle} act={action => void submit(action)} />}
      {tab === 'materials' && <Materials data={data} />}
      {data.recent.length > 0 && <section aria-label="Завершённые работы"><h2>Завершённые работы</h2><ul className="craft-list">
        {data.recent.map(j => <li key={j.id}><div><strong>{j.name}</strong><p>{j.reward} × {j.quantity}</p>
          {j.discovery && <p className="craft-discovery">Новая схема — {j.discovery}</p>}</div></li>)}</ul></section>}
      {(before || data.next_before) && <nav className="social-tabs" aria-label="Страницы журнала">
        {before && <Link to={`?tab=${tab}`}>К последним работам</Link>}
        {data.next_before && <Link to={`?tab=${tab}&before=${data.next_before}`}>Предыдущие работы</Link>}
      </nav>}
      <p><Link to="/inventory">Инвентарь персонажа</Link></p>
    </> : !readError && <p role="status">Загрузка ремесла…</p>}
  </div>
}
function Countdown({deadline}: {deadline: number}) {
  const [now, setNow] = useState(() => performance.now())
  useEffect(() => {
    const interval = window.setInterval(() => setNow(performance.now()), 500)
    return () => window.clearInterval(interval)
  }, [])
  return <time>{duration(secondsLeft(deadline, now))}</time>
}
function Materials({data}: {data: Workshop}) {
  const held = data.materials.filter(m => BigInt(m.quantity) > 0n)
  return held.length ? <ul className="craft-list" aria-label="Материалы в запасе">{held.map(m =>
    <li key={m.id}><div>{m.name}<p>Грейд {m.grade}</p></div><strong>{m.quantity}</strong></li>)}</ul>
    : <p>Запас пуст. Материалы поступают сюда после ресурсных миссий.</p>
}
