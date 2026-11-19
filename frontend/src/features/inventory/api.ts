import { apiRequest } from '../../shared/api/client'

export function inventory(accountId: number, characterId: number, before?: string, signal?: AbortSignal) {
  return apiRequest('get', '/api/inventory', { headers: { 'X-Account-ID': accountId }, query: { character_id: characterId, ...(before ? { before } : {}) }, signal })
}
