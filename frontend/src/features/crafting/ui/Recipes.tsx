import { useState } from 'react'
import ItemCard from '../../../entities/item/ItemCard'
import { Button, Select } from '../../../shared/ui/kit'
import { duration, recipeStock, type Action, type Recipe, type Workshop } from '../model/workshop'

type Props = {
  data: Workshop
  classId: number
  classNames: Map<number, string>
  blocked: boolean
  act: (action: Action) => void
}

export default function Recipes(props: Props) {
  const known = props.data.recipes.filter(r => r.learned)
  if (!known.length) return <p>Изучите у тренера производственную профессию и базовый рецепт.</p>
  return <section aria-label="Изученные рецепты">{known.map(recipe =>
    <RecipeCard {...props} key={recipe.id} recipe={recipe} />)}</section>
}

function RecipeCard({ data, recipe, classId, classNames, blocked, act }: Props & { recipe: Recipe }) {
  const [selection, select] = useState<number>()
  const item = recipe.outputs.find(i => i.id === selection) ?? recipe.outputs.find(i => i.class_id === classId) ?? recipe.outputs[0]
  if (!item) return null
  const skill = data.professions.find(p => p.id === recipe.profession_id)?.skill ?? 0
  const enough = recipeStock(recipe, data.materials)
  return <section className="craft-recipe" aria-label={recipe.name}>
    <h2>{recipe.name}</h2>
    <label>Изделие для класса <Select value={item.id} onChange={event => select(Number(event.target.value))}>
      {recipe.outputs.map(i => <option key={i.id} value={i.id}>{classNames.get(i.class_id) ?? i.name}</option>)}
    </Select></label>
    <ItemCard item={item}>
      <div><p>Грейд {recipe.grade} · Требуемый навык {recipe.min_skill} · {duration(recipe.duration_seconds)}</p>
        <ul className="craft-cost">{recipe.ingredients.map(cost => {
          const material = data.materials.find(m => m.id === cost.material_id)
          return <li key={cost.material_id}>{material?.name} — {material?.quantity ?? '0'} из {cost.quantity}</li>
        })}</ul>
      </div>
      <Button data-craft-item={item.code} disabled={blocked || !enough || skill < recipe.min_skill}
        onClick={() => act({ endpoint: 'start', body: { kind: 'craft', target_id: recipe.id, item_template_id: item.id, expected_price: 0 } })}>
        {enough ? 'Скрафтить' : 'Недостаточно материалов'}</Button>
    </ItemCard>
  </section>
}
