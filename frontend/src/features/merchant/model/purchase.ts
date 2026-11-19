import type { components } from '../../../shared/api/schema'
import { apiError } from '../../../shared/api/errors.ts'

type Request = components['schemas']['PurchaseRequest']
type Result = components['schemas']['PurchaseResult']
type Offer = Pick<components['schemas']['MerchantOffer'], 'id' | 'price_credits'>
type Storage = Pick<globalThis.Storage, 'getItem' | 'setItem' | 'removeItem'>
type Snapshot = { pending: Request | null; busy: boolean; error: string; result: Result | null }
const errors: Record<string, string> = {
  insufficient_funds: 'Недостаточно кредитов. Обновите кошелёк.', price_changed: 'Цена изменилась. Обновите товары перед покупкой.',
  character_in_battle: 'Покупка недоступна во время боя.', offer_unavailable: 'Этот товар больше недоступен. Обновите товары.',
  merchant_unavailable: 'Торговец сейчас недоступен.', purchase_conflict: 'Данные покупки не совпали. Обновите страницу.',
  character_changed: 'Выбран другой персонаж. Обновляем данные.', account_changed: 'Аккаунт изменился. Обновляем данные.',
}

export function canAfford(balance: string | undefined, price: string) {
  try { return balance !== undefined && BigInt(balance) >= BigInt(price) } catch { return false }
}

// A command survives view changes. Reads never trigger mutations: retry is always explicit.
export class PurchaseCommand {
  private accountId: number
  private characterId: number
  private storage?: Storage
  private key: string
  private snapshot: Snapshot
  private listeners = new Set<() => void>()
  constructor(accountId: number, characterId: number, storage?: Storage) {
    this.accountId = accountId; this.characterId = characterId; this.storage = storage
    this.key = `merchant-purchase:${accountId}:${characterId}`
    let pending: Request | null = null
    try {
      const value = JSON.parse(storage?.getItem(this.key) ?? 'null')
      if (value?.character_id === characterId && Number.isInteger(value.offer_id) && value.offer_id > 0 &&
        typeof value.expected_price === 'string' && /^[1-9]\d*$/.test(value.expected_price) && typeof value.request_id === 'string' && value.request_id.length > 0) {
        pending = { character_id: characterId, offer_id: value.offer_id, expected_price: value.expected_price, request_id: value.request_id }
      }
    } catch { /* sessionStorage can be unavailable; retain commands in memory. */ }
    this.snapshot = { pending, busy: false, error: '', result: null }
  }
  getSnapshot = () => this.snapshot
  subscribe = (listener: () => void) => { this.listeners.add(listener); return () => { this.listeners.delete(listener) } }
  private update(value: Partial<Snapshot>) {
    this.snapshot = { ...this.snapshot, ...value }
    for (const listener of this.listeners) listener()
  }
  private persist(pending: Request | null) {
    try { if (pending) this.storage?.setItem(this.key, JSON.stringify(pending)); else this.storage?.removeItem(this.key) } catch { /* Memory remains authoritative for this tab. */ }
  }
  async run(offer: Offer | null, send: (body: Request, accountId: number) => Promise<Result>) {
    if (this.snapshot.busy) return
    const body = this.snapshot.pending ?? (offer ? {
      character_id: this.characterId, offer_id: offer.id, expected_price: offer.price_credits, request_id: crypto.randomUUID(),
    } : null)
    if (!body) return
    this.persist(body)
    this.update({ pending: body, busy: true, error: '', result: null })
    try {
      const result = await send(body, this.accountId)
      this.persist(null)
      this.update({ pending: null, result })
      return result
    } catch (cause) {
      const failure = apiError(cause)
      // Authentication/actor failures happen before receipt lookup. They cannot prove
      // that an earlier attempt with a lost response did not commit.
      const definitive = failure.status !== undefined && failure.status >= 400 && failure.status < 500 &&
        ['invalid_request', 'purchase_conflict', 'price_changed', 'insufficient_funds', 'character_in_battle', 'merchant_unavailable', 'offer_unavailable'].includes(failure.code ?? '')
      if (definitive) this.persist(null)
      this.update({ pending: definitive ? null : body, error: definitive ? errors[failure.code ?? ''] ?? failure.message : 'Ответ о покупке не получен. Проверьте покупку повторно: повторное списание исключено.' })
      throw cause
    } finally { this.update({ busy: false }) }
  }
}

export async function executePurchase(command: PurchaseCommand, offer: Offer | null, send: (body: Request, accountId: number) => Promise<Result>, scope: { current(): boolean; success(): void; failure(cause: unknown): void }) {
  if (!scope.current()) return
  try {
    const result = await command.run(offer, send)
    if (result && scope.current()) scope.success()
  } catch (cause) { if (scope.current()) scope.failure(cause) }
}

const commands = new Map<string, PurchaseCommand>()
export function purchaseCommand(accountId: number, characterId: number) {
  const key = `${accountId}:${characterId}`
  let command = commands.get(key)
  if (!command) {
    let storage: Storage | undefined
    try { storage = window.sessionStorage } catch { /* Private browser policies can deny access. */ }
    command = new PurchaseCommand(accountId, characterId, storage)
    commands.set(key, command)
  }
  return command
}
