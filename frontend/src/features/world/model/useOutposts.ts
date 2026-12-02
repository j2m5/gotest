import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import { apiError } from '../../../shared/api/errors'
import { useCombat } from '../../combat/model/context'
import { useWallet } from '../../wallet/model/context'
import { planetOutposts, strikeOutpost } from '../api'
import { strikeCommand } from './strike'
import type { components } from '../../../shared/api/schema'

export function useOutposts(accountId: number, characterId: number, planetId: number, onChanged: () => void) {
  const { store, current, report } = useGameActor(accountId, characterId)
  const { session } = useCombat()
  const { reload: reloadWallet } = useWallet()
  const command = useMemo(() => strikeCommand(accountId, characterId), [accountId, characterId])
  const action = useSyncExternalStore(command.subscribe, command.getSnapshot)
  const [data, setData] = useState<components['schemas']['OutpostCatalog'] | null>(null)
  const [error, setError] = useState('')
  const [captureRevision, setCaptureRevision] = useState(0)
  const read = useRef<AbortController | null>(null)
  const previous = useRef<components['schemas']['OutpostCatalog'] | null>(null)
  const mounted = useRef(false)
  const reload = useCallback(async () => {
    if (!mounted.current || !current() || command.getSnapshot().busy) return
    read.current?.abort()
    const controller = new AbortController(); read.current = controller
    const valid = () => mounted.current && current() && !controller.signal.aborted && read.current === controller
    try {
      const result = await planetOutposts(accountId, characterId, planetId, controller.signal)
      if (valid()) {
        const captured = previous.current && result.outposts.some(item => {
          const before = previous.current!.outposts.find(target => target.id === item.id)
          return before && before.owner?.id !== item.owner?.id
        })
        const changed = previous.current && result.outposts.some(item => {
          const before = previous.current!.outposts.find(target => target.id === item.id)
          return before && (before.owner?.id !== item.owner?.id || before.guards_left !== item.guards_left || before.assault_key !== item.assault_key)
        })
        previous.current = result
        setData(result); setError('')
        if (changed) onChanged()
        if (captured) setCaptureRevision(value => value + 1)
      }
    } catch (cause) {
      if (!valid()) return
      report(cause, setError)
      if (['position_changed', 'planet_changed', 'world_access_denied'].includes(apiError(cause).code ?? '')) onChanged()
    }
  }, [accountId, characterId, planetId, current, report, command, onChanged])
  useEffect(() => {
    mounted.current = true
    queueMicrotask(() => void reload())
    const refresh = () => { if (document.visibilityState === 'visible') void reload() }
    window.addEventListener('focus', refresh); document.addEventListener('visibilitychange', refresh)
    return () => {
      mounted.current = false; read.current?.abort()
      window.removeEventListener('focus', refresh); document.removeEventListener('visibilitychange', refresh)
    }
  }, [reload])
  const hasOutposts = !!data?.outposts.length
  useEffect(() => {
    if (!hasOutposts) return
    const timer = window.setInterval(() => { if (document.visibilityState === 'visible') void reload() }, 5000)
    return () => window.clearInterval(timer)
  }, [reload, hasOutposts])
  useEffect(() => {
    if (!action.result?.captured && captureRevision === 0) return
    // Capture rewards are delivered by the worker after the strike transaction.
    // Reconcile once it has had time to deliver, without requiring tab focus.
    const timer = window.setTimeout(() => {
      if (!current()) return
      reloadWallet(); void store.refresh({ fresh: true }); void session.refresh()
    }, 2000)
    return () => window.clearTimeout(timer)
  }, [action.result, captureRevision, current, reloadWallet, store, session])
  const strike = async (target: components['schemas']['Outpost'] | null) => {
    if (!mounted.current || !current() || target && error) return
    read.current?.abort()
    try {
      await command.run(target, body => strikeOutpost(accountId, body))
    } catch (cause) {
      if (mounted.current && current()) report(cause, () => {})
    } finally {
      if (mounted.current && current()) {
        await Promise.allSettled([store.refresh({ fresh: true }), session.refresh()])
        if (mounted.current && current()) { reloadWallet(); onChanged(); void reload() }
      }
    }
  }
  return { data, error, reload, action, strike }
}
