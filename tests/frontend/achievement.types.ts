import type { components } from '../../frontend/src/shared/api/schema'
import { apiRequest } from '../../frontend/src/shared/api/client'

type Reward = NonNullable<components['schemas']['BattleEvent']['achievement']>

export const achievement: Reward = { code: 'capital_elite_victory', name: 'Защитник столицы', cartel_coins: '5' }
// @ts-expect-error cartel coins retain exact int64 precision as a decimal string
export const numericReward: Reward = { code: 'capital_elite_victory', name: 'Защитник столицы', cartel_coins: 5 }
// @ts-expect-error the title is required in the immutable reward snapshot
export const missingTitle: Reward = { code: 'capital_elite_victory', cartel_coins: '5' }
export const historicalReward: components['schemas']['BattleEvent']['achievement'] = undefined

export async function checkAccountAchievements() {
  const { achievements } = await apiRequest('get', '/api/account/achievements', { headers: { 'X-Account-ID': 1 } })
  for (const entry of achievements) {
    entry.code satisfies string
    entry.name satisfies string
    entry.earned_at satisfies string
  }
  // @ts-expect-error the authenticated session determines whose achievements are returned
  await apiRequest('get', '/api/account/achievements', { query: { user_id: 2 } })
}
