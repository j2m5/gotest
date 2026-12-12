import { Button } from '../../../shared/ui/kit'
import type { Action, Workshop } from '../model/workshop'

type Props = { data: Workshop; disabled: boolean; act: (action: Action) => void }
const groups = [
  ['crafting', 'Производственные'], ['gathering', 'Собирательные'], ['mission', 'Миссионные'],
] as const

export default function Trainer({ data, disabled, act }: Props) {
  const learned = data.professions.filter(p => p.skill > 0)
  const production = learned.find(p => p.kind === 'crafting')
  const supportCount = learned.filter(p => p.kind !== 'crafting').length
  const recipes = data.recipes.filter(r => r.source === 'trainer' && r.profession_id === production?.id)
  return <section aria-label="Тренер профессий">
    <p>Производственная профессия {production ? '1' : '0'} из 1 · Вспомогательные {supportCount} из 2</p>
    {recipes.length > 0 && <><h2>Базовые рецепты</h2><ul className="craft-list">{recipes.map(r =>
      <li key={r.id}><div><strong>{r.name}</strong><p>Грейд {r.grade} · Навык {r.min_skill} · {r.price_credits} кр.</p></div>
        {r.learned ? <span>Изучен</span> : <Button data-train-recipe={r.id}
          disabled={disabled || BigInt(data.credits) < BigInt(r.price_credits) || (production?.skill ?? 0) < r.min_skill}
          onClick={() => act({ endpoint: 'train', body: { kind: 'recipe', target_id: r.id, expected_price: r.price_credits } })}>Изучить рецепт</Button>}</li>
    )}</ul></>}
    {groups.map(([kind, title]) => <section key={kind}><h2>{title}</h2>
      <ul className="craft-list">{data.professions.filter(p => p.kind === kind).map(p => {
        const recipe = data.recipes.find(r => r.profession_id === p.id && r.source === 'trainer')
        const sources = recipe?.ingredients.map(i => {
          const material = data.materials.find(m => m.id === i.material_id)
          return data.professions.find(x => x.id === material?.profession_id)?.name
        }).filter(Boolean)
        const material = data.materials.filter(m => m.profession_id === p.id).map(m => m.name)
        const full = kind === 'crafting' ? !!production : supportCount >= 2
        return <li key={p.id}><div><strong>{p.name}</strong>
          {recipe && <p>{recipe.name} · {sources?.join(' и ')}</p>}
          {material.length > 0 && <p>{material.join(', ')}</p>}
        </div>{p.skill > 0 ? <span>Навык {p.skill}</span> : <Button data-train-profession={p.code} variant="secondary"
          disabled={disabled || full || BigInt(data.credits) < BigInt(p.price_credits)}
          onClick={() => act({ endpoint: 'train', body: { kind: 'profession', target_id: p.id, expected_price: p.price_credits } })}>
          {full ? 'Слот занят' : `Изучить за ${p.price_credits} кр.`}</Button>}</li>
      })}</ul></section>)}
  </section>
}
