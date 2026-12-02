import type { components } from '../../frontend/src/shared/api/schema'

export function checkMajorOrder(navigation: components['schemas']['WorldNavigation']) {
  const order = navigation.major_order
  if (order) {
    order.status satisfies 'active' | 'completed' | 'expired'
    order.victories satisfies number
    order.required_victories satisfies number
    order.starts_at satisfies string
    order.ends_at satisfies string
    order.planet_id satisfies number
    order.location_id satisfies number
    order.planet_name satisfies string
    order.location_name satisfies string
  }
  const reason: components['schemas']['WorldDestination']['reason'] = 'major_order'
  return reason
}
