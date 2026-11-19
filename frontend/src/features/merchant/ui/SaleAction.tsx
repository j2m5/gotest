import { useState } from 'react'
import type { components } from '../../../shared/api/schema'
import { Button } from '../../../shared/ui/kit'
import { formatAmount } from '../../wallet/format'
import { canSell } from '../model/sale'

type Quote = { id: string; sell_price_credits: string; name: string }
export default function SaleAction({ item, disabled, sell }: {
  item: components['schemas']['InventoryItem']; disabled: boolean
  sell(item: { id: string; sell_price_credits: string }): Promise<void>
}) {
  const [quote, setQuote] = useState<Quote | null>(null)
  if (!quote && !canSell(item.sell_price_credits)) return <span className="muted">Торговец сейчас не покупает этот предмет.</span>
  return <div className="equipment-choice">
    {quote ? <div role="group" aria-label={`Подтверждение продажи ${quote.name}`}>
      <p>Продать «{quote.name}» за {formatAmount(quote.sell_price_credits)} кредитов? Вернуть предмет нельзя.</p>
      <div className="item-page__actions">
        <Button disabled={disabled} onClick={() => { setQuote(null); void sell(quote) }}>Подтвердить продажу</Button>
        <Button variant="secondary" onClick={() => setQuote(null)}>Отмена</Button>
      </div>
    </div> : <Button variant="secondary" disabled={disabled} onClick={() => setQuote({ id: item.id, sell_price_credits: item.sell_price_credits, name: item.template.name })}>Продать за {formatAmount(item.sell_price_credits)} кредитов</Button>}
  </div>
}
