import type { components } from '../../../shared/api/schema'
import { apiError } from '../../../shared/api/errors.ts'

type Request = components['schemas']['SaleRequest']
type Result = components['schemas']['SaleResult']
type Item = { id: string; sell_price_credits: string }
type Storage = Pick<globalThis.Storage, 'getItem' | 'setItem' | 'removeItem'>
type Snapshot = { pending: Request | null; busy: boolean; error: string; result: Result | null }
const failures: Record<string, { status: number; message: string }> = {
  sale_item_unavailable: { status: 404, message: 'Предмет больше недоступен для продажи. Обновите инвентарь.' },
  sale_item_equipped: { status: 409, message: 'Сначала снимите предмет в экипировке.' },
  sale_conflict: { status: 409, message: 'Данные продажи не совпали. Обновите инвентарь.' },
  price_changed: { status: 409, message: 'Цена изменилась. Обновите инвентарь и подтвердите новую цену.' },
  merchant_unavailable: { status: 404, message: 'Торговец сейчас недоступен.' },
  character_in_battle: { status: 409, message: 'Продажа недоступна во время боя.' },
  invalid_request: { status: 400, message: 'Не удалось принять продажу. Обновите инвентарь.' },
}
export function canSell(price: string | undefined) {
  return typeof price === 'string' && /^[1-9]\d*$/.test(price) && price.length <= 19 && BigInt(price) <= 9223372036854775807n
}
export class SaleCommand {
  private accountId: number
  private characterId: number
  private storage?: Storage
  private key: string
  private snapshot: Snapshot
  private listeners = new Set<() => void>()
  constructor(accountId: number, characterId: number, storage?: Storage) {
    this.accountId = accountId; this.characterId = characterId; this.storage = storage
    this.key = `merchant-sale:${accountId}:${characterId}`
    let pending: Request | null = null
    try {
      const value = JSON.parse(storage?.getItem(this.key) ?? 'null')
      if (value?.character_id === characterId && canSell(value.item_id) && canSell(value.expected_price) &&
        typeof value.request_id === 'string' && value.request_id.length > 0) {
        pending = Object.freeze({ character_id: characterId, item_id: value.item_id, expected_price: value.expected_price, request_id: value.request_id })
      }
    } catch { /* Storage policies can deny access; commands still survive in memory. */ }
    this.snapshot = { pending, busy: false, error: '', result: null }
  }
  getSnapshot = () => this.snapshot
  subscribe = (listener: () => void) => { this.listeners.add(listener); return () => { this.listeners.delete(listener) } }
  private update(value: Partial<Snapshot>) {
    this.snapshot = { ...this.snapshot, ...value }
    for (const listener of this.listeners) listener()
  }
  private persist(body: Request | null) {
    try { if (body) this.storage?.setItem(this.key, JSON.stringify(body)); else this.storage?.removeItem(this.key) } catch { /* Keep the original command in memory. */ }
  }
  async run(item: Item | null, send: (body: Request, accountId: number) => Promise<Result>) {
    if (this.snapshot.busy || (item && this.snapshot.pending)) return
    if (item && (!canSell(item.id) || !canSell(item.sell_price_credits))) return
    const body = this.snapshot.pending ?? (item ? Object.freeze({
      character_id: this.characterId, item_id: item.id, expected_price: item.sell_price_credits, request_id: crypto.randomUUID(),
    }) : null)
    if (!body) return
    this.persist(body)
    this.update({ pending: body, busy: true, error: '', result: null })
    try {
      const result = await send({ ...body }, this.accountId)
      this.persist(null)
      this.update({ pending: null, result })
      return result
    } catch (cause) {
      const failure = apiError(cause)
      const rejection = failures[failure.code ?? '']
      const definitive = Boolean(rejection && rejection.status === failure.status)
      if (definitive) this.persist(null)
      this.update({ pending: definitive ? null : body, error: definitive ? rejection.message : 'Ответ о продаже не получен. Проверьте результат продажи перед следующей: повторное начисление исключено.' })
      throw cause
    } finally { this.update({ busy: false }) }
  }
}
export async function executeSale(command: SaleCommand, item: Item | null, send: (body: Request, accountId: number) => Promise<Result>, scope: { current(): boolean; success(): void; failure(cause: unknown): void }) {
  if (!scope.current()) return
  try {
    const result = await command.run(item, send)
    if (result && scope.current()) scope.success()
  } catch (cause) { if (scope.current()) scope.failure(cause) }
}

const commands = new Map<string, SaleCommand>()
export function saleCommand(accountId: number, characterId: number) {
  const key = `${accountId}:${characterId}`
  let command = commands.get(key)
  if (!command) {
    let storage: Storage | undefined
    try { storage = window.sessionStorage } catch { /* Private browser policies can deny access. */ }
    command = new SaleCommand(accountId, characterId, storage)
    commands.set(key, command)
  }
  return command
}
