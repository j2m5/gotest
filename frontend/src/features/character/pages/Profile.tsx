import { Link, Navigate } from 'react-router-dom'
import { useAccount } from '../../../entities/account/context'
import CharacterIdentity from '../../../entities/character/CharacterIdentity'
import { useCharacterResources } from '../../../entities/character/useCharacterResources'
import { useCharacterCatalog } from '../model/useCharacterCatalog'
import CatalogFeedback from '../ui/CatalogFeedback'
import AccountAchievements from '../ui/AccountAchievements'
import GameLayout from '../ui/GameLayout'
import { useEquipment } from '../../equipment/model/useEquipment'
import AttributePanel from '../../equipment/ui/AttributePanel'
import { Alert, Button } from '../../../shared/ui/kit'

export default function Profile() {
  const { user, roster } = useAccount()
  const catalogState = useCharacterCatalog()
  const character = roster?.characters.find(item => item.id === roster.active_character_id)
  const resources = useCharacterResources(character)
  if (!character) return <Navigate to="/characters" replace />
  return <GameLayout character={character} catalog={catalogState.catalog}>
    <CharacterIdentity character={character} catalog={catalogState.catalog} heading="h1" />
    <CatalogFeedback {...catalogState} />
    <p className="experience-row">Опыт: {character.experience}</p>
    <dl className="character-stats" aria-label="Характеристики персонажа">
      <div><dt>Здоровье</dt><dd>{resources.hp} / {character.hp}</dd></div>
      <div><dt>Энергия</dt><dd>{resources.mp} / {character.mp}</dd></div>
    </dl>
    {user && <ProfileDetails key={`${user.id}:${character.id}`} accountId={user.id} characterId={character.id} />}
    <nav className="section-menu" aria-label="Разделы игры">
      <Link to="/equipment">Экипировка</Link>
      <Link to="/inventory">Инвентарь</Link>
      <Link to="/game"><img className="icon" src="/images/icons/home.png" alt="" width={25} height={25} />На главную</Link>
    </nav>
  </GameLayout>
}

function ProfileDetails({ accountId, characterId }: { accountId: number; characterId: number }) {
  const state = useEquipment(accountId, characterId)
  return <>
    {state.loading && <p role="status">Загрузка характеристик…</p>}
    {state.error && <Alert variant="error">{state.error} <Button variant="secondary" onClick={() => void state.reload()}>Обновить характеристики</Button></Alert>}
    {state.data && <AttributePanel attributes={state.data.attributes} />}
    <AccountAchievements accountId={accountId} characterId={characterId} />
  </>
}
