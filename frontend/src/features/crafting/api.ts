import { apiRequest } from '../../shared/api/client'
import type { Pending } from './model/workshop'

export function workshop(accountId: number, characterId: number, before: string | undefined, signal: AbortSignal) {
  return apiRequest('get', '/api/crafting', { headers: { 'X-Account-ID': accountId }, query: { character_id: characterId, before }, signal })
}
export function sendWork(accountId: number, pending: Pending) {
  const headers = { 'X-Account-ID': accountId }
  return pending.endpoint === 'train'
    ? apiRequest('post', '/api/crafting/train', { headers, body: pending.body })
    : apiRequest('post', '/api/crafting/start', { headers, body: pending.body })
}
