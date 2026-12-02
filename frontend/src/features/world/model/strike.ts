import type { components } from '../../../shared/api/schema'
import { apiError } from '../../../shared/api/errors.ts'

type Request = components['schemas']['OutpostStrikeRequest']
type Result = components['schemas']['OutpostStrikeResult']
type Target = Pick<components['schemas']['Outpost'], 'id' | 'assault_key' | 'can_attack'>
type Storage = Pick<globalThis.Storage, 'getItem' | 'setItem' | 'removeItem'>
type Snapshot = { pending: Request | null; busy: boolean; error: string; result: Result | null }

// Unknown responses retain the original round and request across navigation and
// reload. Only the explicit retry action sends an existing command again.
export class StrikeCommand {
  private characterId: number
  private storage?: Storage
  private storageKey: string
  private snapshot: Snapshot
  private listeners = new Set<() => void>()
  constructor(accountId: number, characterId: number, storage?: Storage) {
    this.characterId = characterId; this.storage = storage
    this.storageKey = `outpost-strike:${accountId}:${characterId}`
    let pending: Request | null = null
    try {
      const value = JSON.parse(storage?.getItem(this.storageKey) ?? 'null')
      if (value?.character_id === characterId && Number.isInteger(value.outpost_id) && value.outpost_id > 0 &&
        typeof value.assault_key === 'string' && value.assault_key.length > 0 && value.assault_key.length <= 128 &&
        typeof value.request_key === 'string' && /^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$/.test(value.request_key)) {
        pending = { character_id: characterId, outpost_id: value.outpost_id, assault_key: value.assault_key, request_key: value.request_key }
      }
    } catch { /* Storage is optional; keep uncertain commands in memory. */ }
    this.snapshot = { pending, busy: false, error: '', result: null }
  }
  getSnapshot = () => this.snapshot
  subscribe = (listener: () => void) => { this.listeners.add(listener); return () => { this.listeners.delete(listener) } }
  private update(patch: Partial<Snapshot>) {
    this.snapshot = { ...this.snapshot, ...patch }; this.listeners.forEach(listener => listener())
  }
  private persist(body: Request | null) {
    try { if (body) this.storage?.setItem(this.storageKey, JSON.stringify(body)); else this.storage?.removeItem(this.storageKey) } catch { /* Memory remains available. */ }
  }
  async run(target: Target | null, send: (body: Request) => Promise<Result>) {
    if (this.snapshot.busy || target && this.snapshot.pending) return
    const body = this.snapshot.pending ?? (target?.can_attack && target.assault_key ? {
      character_id: this.characterId, outpost_id: target.id, assault_key: target.assault_key, request_key: crypto.randomUUID(),
    } : null)
    if (!body) return
    this.persist(body); this.update({ pending: body, busy: true, error: '', result: null })
    try {
      const result = await send(body)
      this.persist(null); this.update({ pending: null, result })
      return result
    } catch (cause) {
      const failure = apiError(cause)
      const definitive = failure.status !== undefined && failure.status >= 400 && failure.status < 500 &&
        ['invalid_request', 'outpost_unavailable', 'outpost_cooldown', 'global_cooldown', 'insufficient_energy',
          'character_in_battle', 'character_defeated', 'position_changed', 'world_access_denied', 'planet_changed'].includes(failure.code ?? '')
      if (definitive) this.persist(null)
      this.update({ pending: definitive ? null : body, error: definitive ? failure.message : 'Ответ об ударе не получен. Проверьте результат повторно: второй удар не будет нанесён.' })
      throw cause
    } finally { this.update({ busy: false }) }
  }
}

const commands = new Map<string, StrikeCommand>()
export function strikeCommand(accountId: number, characterId: number) {
  const key = `${accountId}:${characterId}`
  let command = commands.get(key)
  if (!command) {
    let storage: Storage | undefined
    try { storage = window.sessionStorage } catch { /* Browser policy can deny storage. */ }
    command = new StrikeCommand(accountId, characterId, storage); commands.set(key, command)
  }
  return command
}
