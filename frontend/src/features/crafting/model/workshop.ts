import type { components } from '../../../shared/api/schema'

type Schemas = components['schemas']
type Train = Schemas['CraftTrainInput']
type Start = Schemas['CraftStartInput']
export type Workshop = Schemas['CraftView']
export type Recipe = Schemas['CraftRecipe']
export type Action =
  | { endpoint: 'train'; body: Omit<Train, 'character_id' | 'request_id'> }
  | { endpoint: 'start'; body: Omit<Start, 'character_id' | 'request_id'> }
export type Pending = { endpoint: 'train'; body: Train } | { endpoint: 'start'; body: Start }

type Saved = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

export class CraftCommands {
  private key: string
  private characterId: number
  private storage?: Saved
  pending: Pending | null = null

  constructor(accountId: number, characterId: number, storage?: Saved) {
    this.key = `crafting:${accountId}:${characterId}`
    this.characterId = characterId
    try {
      this.storage = storage ?? globalThis.sessionStorage
      const stored = JSON.parse(this.storage?.getItem(this.key) ?? 'null')
      if ((stored?.endpoint === 'train' || stored?.endpoint === 'start') &&
        stored.body?.character_id === characterId && typeof stored.body.request_id === 'string') this.pending = stored
    } catch { /* The in-memory receipt also works when storage is disabled. */ }
  }

  begin(action: Action): Pending | null {
    if (this.pending) return null
    const receipt = { character_id: this.characterId, request_id: crypto.randomUUID() }
    this.pending = action.endpoint === 'train'
      ? { endpoint: 'train', body: { ...action.body, ...receipt } }
      : { endpoint: 'start', body: { ...action.body, ...receipt } }
    try { this.storage?.setItem(this.key, JSON.stringify(this.pending)) } catch { /* Keep in memory. */ }
    return this.pending
  }

  complete() {
    const receipt = this.pending
    this.pending = null
    try {
      if (receipt && this.storage?.getItem(this.key) === JSON.stringify(receipt)) this.storage.removeItem(this.key)
    } catch { /* The in-memory receipt has already been cleared. */ }
  }
}

export function discoveryLabel({ attempt, guaranteed_at, chance_bp }: Schemas['CraftDiscovery']) {
  const chance = chance_bp === 10000 ? 'Схема гарантирована' : `Шанс схемы — ${(chance_bp / 100).toLocaleString('ru-RU')}%`
  return `${chance} · Попытка ${attempt} из ${guaranteed_at}`
}

export function recipeStock(recipe: Pick<Recipe, 'ingredients'>, materials: Pick<Schemas['CraftMaterial'], 'id' | 'quantity'>[]) {
  return recipe.ingredients.length > 0 && recipe.ingredients.every(cost =>
    BigInt(materials.find(m => m.id === cost.material_id)?.quantity ?? '0') >= BigInt(cost.quantity))
}
export function secondsLeft(deadline: number, now: number) {
  return Math.max(0, Math.ceil((deadline - now) / 1000))
}
export function duration(seconds: number) {
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  return [minutes && `${minutes} мин`, (rest || !minutes) && `${rest} с`].filter(Boolean).join(' ')
}
