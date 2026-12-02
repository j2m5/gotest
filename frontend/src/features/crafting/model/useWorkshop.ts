import { useCallback, useEffect, useRef, useState } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import { apiError } from '../../../shared/api/errors'
import { useWallet } from '../../wallet/model/context'
import { sendWork, workshop } from '../api'
import { CraftCommands, type Action, type Workshop } from './workshop'

export function useWorkshop(accountId: number, characterId: number, before?: string) {
  const { current, report } = useGameActor(accountId, characterId)
  const { reload: reloadWallet } = useWallet()
  const [commands] = useState(() => new CraftCommands(accountId, characterId))
  const [data, setData] = useState<Workshop | null>(null)
  const [deadline, setDeadline] = useState<number | null>(null)
  const [failure, setFailure] = useState('')
  const [readError, setReadError] = useState('')
  const [message, setMessage] = useState('')
  const [pending, setPending] = useState(commands.pending)
  const [sending, setSending] = useState(false)
  const active = useRef(false)
  const blocked = useRef(false)
  const reading = useRef<AbortController | null>(null)

  const reload = useCallback(async () => {
    if (!active.current || !current()) return
    reading.current?.abort()
    const controller = new AbortController()
    reading.current = controller
    try {
      const next = await workshop(accountId, characterId, before, controller.signal)
      if (!controller.signal.aborted && current()) {
        setData(next)
        setDeadline(next.active ? performance.now() + Math.max(0, Date.parse(next.active.finishes_at) - Date.parse(next.server_time)) : null)
        setReadError('')
      }
    } catch (cause) {
      if (!controller.signal.aborted) report(cause, setReadError)
    }
  }, [accountId, characterId, before, current, report])

  useEffect(() => {
    active.current = true
    queueMicrotask(() => { if (active.current) void reload() })
    const visible = () => { if (!document.hidden) void reload() }
    document.addEventListener('visibilitychange', visible)
    window.addEventListener('pageshow', visible)
    return () => {
      active.current = false
      reading.current?.abort()
      document.removeEventListener('visibilitychange', visible)
      window.removeEventListener('pageshow', visible)
    }
  }, [reload])

  useEffect(() => {
    if (deadline === null) return
    const timer = window.setTimeout(() => { void reload() }, Math.max(0, deadline - performance.now()) + 50)
    return () => window.clearTimeout(timer)
  }, [deadline, reload])

  async function submit(action?: Action) {
    if (blocked.current || !active.current || !current()) return
    const request = action ? commands.begin(action) : commands.pending
    if (!request) return
    blocked.current = true
    setSending(true)
    setPending(request)
    setFailure('')
    setMessage('')
    try {
      await sendWork(accountId, request)
      commands.complete()
      if (active.current && current()) {
        setPending(null)
        setMessage(request.endpoint === 'train' ? (request.body.kind === 'profession' ? 'Профессия изучена.' : 'Рецепт изучен.') : '')
        reloadWallet()
        await reload()
      }
    } catch (cause) {
      const { status } = apiError(cause)
      if (status !== undefined && status >= 400 && status < 500 && status !== 408 && status !== 429) commands.complete()
      if (active.current && current()) {
        setPending(commands.pending)
        report(cause, setFailure)
        await reload()
      }
    } finally {
      blocked.current = false
      if (active.current && current()) setSending(false)
    }
  }
  return { data, deadline, readError, failure, message, sending, pending, submit, reload }
}
