import { useEffect, useState } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import type { components } from '../../../shared/api/schema'
import { Alert, Button } from '../../../shared/ui/kit'
import { accountAchievements } from '../api'

const earnedDate = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long' })
type Result = components['schemas']['AccountAchievements'] | { error: string }

export default function AccountAchievements({ accountId, characterId }: { accountId: number; characterId: number }) {
  const { current, report } = useGameActor(accountId, characterId)
  const [result, setResult] = useState<Result | null>(null)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    const valid = () => !controller.signal.aborted && current()
    void accountAchievements(accountId, controller.signal).then(data => {
      if (valid()) setResult(data)
    }, cause => {
      if (valid()) report(cause, error => setResult({ error }))
    })
    return () => controller.abort()
  }, [accountId, current, report, attempt])

  useEffect(() => {
    const refresh = () => { if (document.visibilityState === 'visible') setAttempt(value => value + 1) }
    window.addEventListener('focus', refresh)
    document.addEventListener('visibilitychange', refresh)
    return () => {
      window.removeEventListener('focus', refresh)
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [])

  const retry = () => { setResult(null); setAttempt(value => value + 1) }
  return <section className="profile-achievements" aria-labelledby="profile-achievements-heading">
    <h2 id="profile-achievements-heading">Достижения аккаунта</h2>
    {!result ? <p role="status">Загрузка достижений…</p>
      : 'error' in result ? <Alert variant="error">{result.error} <Button variant="secondary" onClick={retry}>Повторить загрузку</Button></Alert>
      : result.achievements.length === 0 ? <p className="muted">Пока нет полученных достижений.</p>
      : <ul>{result.achievements.map(entry => <li key={entry.code} data-achievement-code={entry.code}>
        <span>{entry.name}</span>{' '}
        <time dateTime={entry.earned_at}>{earnedDate.format(new Date(entry.earned_at))}</time>
      </li>)}</ul>}
  </section>
}
