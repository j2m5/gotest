import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { useGameActor } from '../../../entities/account/useGameActor'
import { useWallet } from '../../wallet/model/context'
import { sell } from '../api'
import { executeSale, saleCommand } from './sale'

export function useSale(accountId: number, characterId: number, reloadInventory: () => void) {
  const { current, report } = useGameActor(accountId, characterId)
  const { reload: reloadWallet } = useWallet()
  const [command] = useState(() => saleCommand(accountId, characterId))
  const state = useSyncExternalStore(command.subscribe, command.getSnapshot)
  const alive = useRef(false)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  useEffect(() => {
    if (state.result && current()) { reloadInventory(); reloadWallet() }
  }, [state.result, current, reloadInventory, reloadWallet])
  const run = (item: Parameters<typeof command.run>[0]) => executeSale(command, item, sell, {
    current: () => alive.current && current(),
    success: () => {},
    failure: cause => report(cause, () => {}),
  })
  return { ...state, run }
}
