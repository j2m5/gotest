import { useCallback, useEffect, useRef, useState } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import { inventory } from '../api'

export function useInventory(accountId: number, characterId: number) {
  const { current, report } = useGameActor(accountId, characterId)
  const [data, setData] = useState<Awaited<ReturnType<typeof inventory>> | null>(null)
  const [error, setError] = useState('')
  const [moreError, setMoreError] = useState('')
  const [morePending, setMorePending] = useState(false)
  const [attempt, setAttempt] = useState(0)
  const read = useRef<AbortController | null>(null)
  const more = useRef<AbortController | null>(null)
  const reload = useCallback(() => {
    if (!current()) return
    read.current?.abort(); more.current?.abort(); more.current = null
    setData(null); setError(''); setMoreError(''); setMorePending(false); setAttempt(value => value + 1)
  }, [current])
  useEffect(() => {
    window.addEventListener('focus', reload)
    return () => window.removeEventListener('focus', reload)
  }, [reload])
  useEffect(() => {
    const controller = new AbortController()
    read.current = controller
    inventory(accountId, characterId, undefined, controller.signal)
      .then(value => { if (!controller.signal.aborted && current()) setData(value) })
      .catch(cause => { if (!controller.signal.aborted && current()) report(cause, setError) })
    return () => { controller.abort(); more.current?.abort() }
  }, [accountId, characterId, attempt, current, report])
  const loadMore = async () => {
    const cursor = data?.next_cursor
    if (!cursor || more.current || !current()) return
    const controller = new AbortController()
    more.current = controller
    setMorePending(true); setMoreError('')
    const valid = () => !controller.signal.aborted && more.current === controller && current()
    try {
      const page = await inventory(accountId, characterId, cursor, controller.signal)
      if (valid()) setData(previous => previous?.next_cursor === cursor ? { ...page, items: [...previous.items, ...page.items] } : previous)
    } catch (cause) {
      if (valid()) report(cause, setMoreError)
    } finally { if (valid()) { more.current = null; setMorePending(false) } }
  }
  return { data, error, moreError, morePending, reload, loadMore }
}
