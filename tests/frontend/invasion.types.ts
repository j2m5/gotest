import type { components } from '../../frontend/src/shared/api/schema'

export function checkInvasion(navigation: components['schemas']['WorldNavigation']) {
  const invasion = navigation.invasion
  if (invasion) {
    invasion.status satisfies 'active' | 'captured' | 'repelled'
    invasion.role satisfies 'attacker' | 'defender'
    invasion.attacker.name satisfies string
    invasion.defender.name satisfies string
    invasion.target_name satisfies string
    invasion.progress satisfies number
    invasion.required_progress satisfies number
    invasion.combat_progress satisfies number
    invasion.outpost_progress satisfies number
    invasion.outposts_held satisfies number
    invasion.outposts_total satisfies number
    invasion.ends_at satisfies string
  }
  const reason: components['schemas']['WorldDestination']['reason'] = 'invasion'
  return reason
}
