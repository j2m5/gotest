import type { components } from '../../../shared/api/schema'
import { apiError } from '../../../shared/api/errors.ts'

type View = components['schemas']['EquipmentView']
type Change = components['schemas']['EquipmentChange']
type Slot = components['schemas']['EquipmentSlot']
type Scope = {
  current(): boolean
  read(accountId: number, characterId: number, signal: AbortSignal): Promise<View>
  send(body: Change, accountId: number): Promise<View>
  changed(): void
  report(cause: unknown): void
}
type Snapshot = { data: View | null; loading: boolean; busy: boolean; error: string; message: string }
const messages: Record<string, string> = {
  equipment_changed: 'Экипировка изменилась в другом окне. Проверьте обновлённые слоты и выберите действие снова.',
  equipment_incompatible: 'Этот предмет не подходит вашему классу или выбранному слоту.',
  equipment_level_required: 'Уровень персонажа недостаточен для этого предмета.',
  equipment_overflow: 'Этот комплект превышает допустимые характеристики. Выберите другой предмет.',
  character_in_battle: 'Изменить экипировку можно после завершения боя.',
  item_not_found: 'Предмет больше не найден. Обновите инвентарь.',
}

// A fresh server view is the only source of revisions. Never retain or replay a write intent.
export class EquipmentSession {
  private accountId: number
  private characterId: number
  private scope: Scope
  private alive = true
  private read: AbortController | null = null
  private snapshot: Snapshot = { data: null, loading: true, busy: false, error: '', message: '' }
  private listeners = new Set<() => void>()
  constructor(accountId: number, characterId: number, scope: Scope) {
    this.accountId = accountId; this.characterId = characterId; this.scope = scope
  }
  getSnapshot = () => this.snapshot
  subscribe = (listener: () => void) => { this.listeners.add(listener); return () => { this.listeners.delete(listener) } }
  private current() { return this.alive && this.scope.current() }
  private update(value: Partial<Snapshot>) {
    if (!this.current()) return
    this.snapshot = { ...this.snapshot, ...value }
    for (const listener of this.listeners) listener()
  }
  // React StrictMode can reconnect the same mounted session after effect cleanup.
  activate() { this.alive = true }
  dispose() { this.alive = false; this.read?.abort(); this.read = null }
  private async fetch() {
    this.read?.abort()
    const controller = new AbortController()
    this.read = controller
    this.update({ data: null, loading: true, error: '' })
    const valid = () => this.current() && !controller.signal.aborted && this.read === controller
    try {
      const data = await this.scope.read(this.accountId, this.characterId, controller.signal)
      if (valid() && data.character_id === this.characterId) this.update({ data })
    } catch (cause) {
      if (valid()) { this.update({ error: apiError(cause).message }); this.scope.report(cause) }
    } finally {
      if (valid()) { this.read = null; this.update({ loading: false }) }
    }
  }
  reload = async () => {
    if (!this.current() || this.snapshot.busy) return
    await this.fetch()
  }
  change = async (slot: Change['slot'], itemId: string | null) => {
    const data = this.snapshot.data
    if (!this.current() || this.snapshot.busy || this.snapshot.loading || !data) return
    this.read?.abort(); this.read = null
    this.update({ busy: true, error: '', message: '' })
    try {
      const result = await this.scope.send({ character_id: this.characterId, slot, item_id: itemId, expected_revision: data.revision }, this.accountId)
      if (this.current() && result.character_id === this.characterId) {
        this.update({ data: result, message: itemId ? 'Предмет надет.' : 'Предмет снят.' })
        this.scope.changed()
      }
    } catch (cause) {
      if (!this.current()) return
      const failure = apiError(cause)
      const uncertain = failure.status === undefined || failure.status >= 500
      this.update({ data: null, message: uncertain
        ? 'Ответ об изменении не получен. Проверяем экипировку. Проверьте результат перед следующим действием.'
        : messages[failure.code ?? ''] ?? failure.message })
      this.scope.report(cause)
      if (this.current()) {
        await this.fetch()
        if (this.current()) this.scope.changed()
      }
    } finally { this.update({ busy: false }) }
  }
}

export function equipChoices(slots: Slot[], category: string) {
  const compatible = slots.filter(slot => slot.template_slot === category)
  const free = compatible.find(slot => !slot.item)
  return free ? [free] : compatible
}
