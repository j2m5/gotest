import { useEffect, useState, useSyncExternalStore } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import { changeEquipment, equipment } from '../api'
import { EquipmentSession } from './session'

export function useEquipment(accountId: number, characterId: number, onChanged?: () => void) {
  const { store, current, report } = useGameActor(accountId, characterId)
  const [session] = useState(() => new EquipmentSession(accountId, characterId, {
    current, read: equipment, send: changeEquipment,
    changed: () => { if (current()) { onChanged?.(); void store.refresh({ fresh: true }) } },
    report: cause => report(cause, () => {}),
  }))
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot)
  useEffect(() => {
    session.activate()
    void session.reload()
    const focus = () => { void session.reload() }
    window.addEventListener('focus', focus)
    return () => { window.removeEventListener('focus', focus); session.dispose() }
  }, [session])
  return { ...state, reload: session.reload, change: session.change }
}
