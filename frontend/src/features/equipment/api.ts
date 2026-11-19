import type { components } from '../../shared/api/schema'
import { apiRequest } from '../../shared/api/client'

export function equipment(accountId: number, characterId: number, signal?: AbortSignal) {
  return apiRequest('get', '/api/equipment', { headers: { 'X-Account-ID': accountId }, query: { character_id: characterId }, signal })
}
export function changeEquipment(body: components['schemas']['EquipmentChange'], accountId: number) {
  return apiRequest('put', '/api/equipment', { headers: { 'X-Account-ID': accountId }, body })
}
