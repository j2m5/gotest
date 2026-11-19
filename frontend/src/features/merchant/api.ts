import { apiRequest } from '../../shared/api/client'
import type { components } from '../../shared/api/schema'

export function merchantCatalog(accountId: number, characterId: number, signal?: AbortSignal) {
  return apiRequest('get', '/api/merchant', { headers: { 'X-Account-ID': accountId }, query: { character_id: characterId }, signal })
}
export function purchase(body: components['schemas']['PurchaseRequest'], accountId: number) {
  return apiRequest('post', '/api/merchant/purchase', { headers: { 'X-Account-ID': accountId }, body })
}
export function sell(body: components['schemas']['SaleRequest'], accountId: number) {
  return apiRequest('post', '/api/merchant/sell', { headers: { 'X-Account-ID': accountId }, body })
}
