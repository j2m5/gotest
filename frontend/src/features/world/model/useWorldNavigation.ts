import { useCallback, useEffect, useRef, useState } from 'react'
import { apiError } from '../../../shared/api/errors'
import { planetCatalog, worldNavigation, travelToPlanet } from '../api'
import { useGameActor } from '../../../entities/account/useGameActor'

async function readWorld(accountId: number, characterId: number, signal: AbortSignal) {
  const [catalog, navigation] = await Promise.all([planetCatalog(accountId, signal), worldNavigation(accountId, characterId, signal)])
  return { planets: catalog.planets, navigation }
}

export function useWorldNavigation(accountId: number, characterId: number) {
  const { store, current, report } = useGameActor(accountId, characterId)
  const [data, setData] = useState<Awaited<ReturnType<typeof readWorld>> | null>(null)
  const [error, setError] = useState('')
  const [actionError, setActionError] = useState('')
  const [notice, setNotice] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [target, setTarget] = useState<number | null>(null)
  const mutation = useRef<AbortController | null>(null)
  const reading = useRef<AbortController | null>(null)
  const reload = useCallback(() => {
    if (!current() || mutation.current) return
    setError(''); setAttempt(value => value + 1)
  }, [current])
  useEffect(() => {
    if (mutation.current) return
    const controller = new AbortController()
    reading.current = controller
    readWorld(accountId, characterId, controller.signal)
      .then(value => { if (!controller.signal.aborted && current()) setData(value) })
      .catch(cause => {
        if (controller.signal.aborted) return
        if (current()) setData(null)
        report(cause, setError)
      })
    return () => {
      controller.abort()
      if (reading.current === controller) reading.current = null
    }
  }, [accountId, characterId, attempt, current, report])
  useEffect(() => () => { mutation.current?.abort(); mutation.current = null }, [])
  useEffect(() => {
    let timer: ReturnType<typeof setInterval> | undefined
    const refresh = () => { if (document.visibilityState === 'visible') reload() }
    const visibility = () => {
      clearInterval(timer)
      if (document.visibilityState !== 'visible') return
      refresh()
      timer = setInterval(refresh, 30_000)
    }
    if (document.visibilityState === 'visible') timer = setInterval(refresh, 30_000)
    window.addEventListener('focus', refresh)
    document.addEventListener('visibilitychange', visibility)
    return () => { clearInterval(timer); window.removeEventListener('focus', refresh); document.removeEventListener('visibilitychange', visibility) }
  }, [reload])
  const order = data?.navigation.major_order
  const invasion = data?.navigation.invasion
  const orderDeadline = order?.status === 'active' ? order.ends_at : undefined
  const invasionDeadline = invasion?.status === 'active' ? invasion.ends_at : undefined
  useEffect(() => {
    const deadlines = [orderDeadline, invasionDeadline]
      .flatMap(deadline => deadline ? [Date.parse(deadline) - Date.now()] : [])
      .filter(remaining => Number.isFinite(remaining) && remaining >= 0)
    if (!deadlines.length) return
    const remaining = Math.min(...deadlines)
    // Read the server outcome once at expiry. A hidden tab refreshes on return;
    // neither the clock nor the client awards progress or closes an operation.
    const timer = setTimeout(() => {
      if (document.visibilityState === 'visible') reload()
    }, Math.min(remaining + 250, 2_147_483_647))
    return () => clearTimeout(timer)
  }, [orderDeadline, invasionDeadline, reload])

  const travel = async (planetId: number) => {
    if (!data || mutation.current || !current()) return
    const controller = new AbortController()
    mutation.current = controller
    // A focus/poll read may still describe the departure position. Invalidate
    // it before the mutation; the successful flight reads its own fresh world.
    reading.current?.abort()
    reading.current = null
    setTarget(planetId); setActionError(''); setNotice('')
    const valid = () => !controller.signal.aborted && mutation.current === controller && current()
    try {
      const result = await travelToPlanet(accountId, { character_id: characterId, planet_id: planetId, from_location_id: data.navigation.position.location.id }, controller.signal)
      if (!valid()) return
      setData(value => value && ({ ...value, navigation: { ...value.navigation, position: result.position, return_required: false } }))
      setNotice(result.returned_home ? 'Доступ к прежней планете закрыт. Вы вернулись в столицу своей фракции.' : `Вы прибыли: ${result.position.planet.name} — ${result.position.location.name}.`)
      await store.refresh({ fresh: true })
      if (!valid()) return
      const updated = await readWorld(accountId, characterId, controller.signal)
      if (valid()) setData(updated)
    } catch (cause) {
      if (!valid()) return
      report(cause, setActionError)
      // Reload authoritative position/permissions after a conflict. Never retry a move.
      if (['position_changed', 'world_access_denied', 'locations_unavailable'].includes(apiError(cause).code ?? '')) {
        setData(null); setError(''); setAttempt(value => value + 1)
      }
    } finally {
      if (mutation.current === controller) {
        mutation.current = null
        if (current()) setTarget(null)
      }
    }
  }
  return { data, error, actionError, notice, target, reload, travel }
}
