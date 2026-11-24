import assert from 'node:assert/strict'
import { launchChrome } from './helpers/chrome.mjs'

const [base, browser, profile, cookie, token, abilityId, locationPath, characterId, locationId, npcId,
  otherLocationPath, otherCharacterId, otherLocationId, otherNpcId] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const evaluate = expression => chrome.evaluate(tab, expression)
  const wait = (expression, label) => chrome.waitFor(tab, expression, label)
  const button = `document.querySelector('[data-ability-id="${abilityId}"][aria-disabled=false]')`
  const reward = `document.querySelector('[data-battle-status=won] .ui-alert--success [data-combat-achievement=capital_elite_victory]')`
  const coins = `document.querySelector('.wallet-strip [data-currency=cartel_coins]')?.dataset.amount`
  const request = (url, method = 'GET', body) => evaluate(`(async () => {
    const response = await fetch(${JSON.stringify(url)}, {
      method: ${JSON.stringify(method)}, headers: { 'Content-Type': 'application/json', 'X-Account-ID': '1' },
      ${body ? `body: JSON.stringify(${JSON.stringify(body)}),` : ''}
    })
    return { status: response.status, body: await response.json() }
  })()`)
  const open = path => chrome.command('Page.navigate', { url: base + path }, tab)
  const profileAchievements = `document.querySelector('h2#profile-achievements-heading')?.closest('section')`
  async function openProfile() {
    await open('/profile')
    await wait(profileAchievements, 'private profile account achievements section')
    assert.equal(await evaluate(profileAchievements + ".getAttribute('aria-labelledby')"), 'profile-achievements-heading')
    assert.equal(await evaluate(profileAchievements + ".querySelector('h2').textContent"), 'Достижения аккаунта')
  }
  async function checkProfileReceipt(receipt) {
    const section = profileAchievements
    await wait(section + `?.querySelector('[data-achievement-code="${receipt.code}"] time')`, 'earned profile achievement date')
    const actual = await evaluate(`(() => {
      const section = ${section}
      const row = section.querySelector('[data-achievement-code="${receipt.code}"]')
      const time = row.querySelector('time')
      return {
        codes: Array.from(section.querySelectorAll('[data-achievement-code]'), row => row.dataset.achievementCode),
        title: row.textContent.includes(${JSON.stringify(receipt.name)}),
        datetime: time.getAttribute('datetime'),
        date: time.textContent,
        expectedDate: new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long' }).format(new Date(${JSON.stringify(receipt.earned_at)})),
      }
    })()`)
    assert.deepEqual(actual.codes, [receipt.code], 'profile shows the account receipt once')
    assert(actual.title, 'profile names the earned achievement')
    assert.equal(actual.datetime, receipt.earned_at, 'semantic date preserves the real receipt timestamp')
    assert.equal(actual.date, actual.expectedDate, 'calendar date uses the browser local timezone')
  }
  async function checkPreviews(character, location, eliteId, earned) {
    const result = await request(`/api/npcs?character_id=${character}&location_id=${location}`)
    assert.equal(result.status, 200)
    assert(result.body.npcs.some(npc => String(npc.id) === eliteId && npc.rank === 'elite'), 'location has the linked elite')
    assert(result.body.npcs.some(npc => npc.rank !== 'elite'), 'location has ordinary controls')
    await wait(`document.querySelectorAll('li[data-npc-id]').length === ${result.body.npcs.length}`, 'location NPC cards')
    for (const npc of result.body.npcs) {
      const selector = `li[data-npc-id="${npc.id}"] [data-npc-achievement=capital_elite_victory]`
      if (String(npc.id) !== eliteId) {
        assert.equal(await evaluate(`document.querySelector('li[data-npc-id="${npc.id}"] [data-npc-achievement]')`), null,
          'unlinked NPC has no achievement preview')
        continue
      }
      await wait(`document.querySelector(${JSON.stringify(selector)})`, 'elite achievement preview')
      const text = await evaluate(`document.querySelector(${JSON.stringify(selector)}).textContent`)
      assert(text.includes('«Защитник столицы»'), 'preview names the achievement')
      if (earned) {
        assert(text.includes('Получено на аккаунте'), 'other character sees account receipt')
        assert(!text.includes('+5'), 'earned preview does not promise the reward again')
      } else {
        assert(text.includes('За первую победу на аккаунте'), 'preview explains account scope')
        assert(text.includes('Монеты картеля +5'), 'preview states the premium reward')
      }
    }
    assert.equal(await evaluate("document.querySelectorAll('[data-npc-achievement]').length"), 1,
      'only the linked elite card has a preview')
  }
  await chrome.command('Network.setCookie', { name: cookie, value: token, url: base, httpOnly: true, sameSite: 'Lax' }, tab)
  await openProfile()
  await wait(profileAchievements + ".textContent.includes('Пока нет полученных достижений.')", 'empty account achievement history')
  assert.equal(await evaluate(profileAchievements + ".querySelectorAll('[data-achievement-code]').length"), 0)
  await open(locationPath)
  await wait("document.querySelector('li[data-npc-id]')", 'location loaded for authorized account')
  await checkPreviews(characterId, locationId, npcId, false)
  const attack = `document.querySelector('[data-attack-npc="${npcId}"]:not(:disabled)')`
  await wait(attack, 'available elite attack')
  await evaluate(attack + '.click()')
  await wait("location.pathname.startsWith('/battle/')", 'battle started from NPC card')
  await wait(button, 'active battle and ready ability')
  assert.equal(await evaluate("document.querySelector('[data-combat-achievement]')"), null)
  await evaluate(button + '.click()')
  await wait(reward, 'achievement in victory result')
  const expected = 'Получено достижение «Защитник столицы». Монеты картеля +5.'
  assert.equal(await evaluate(reward + '.textContent'), expected)
  const journal = await evaluate("document.querySelector('[data-event-kind=won]').textContent")
  assert.ok(journal.includes(expected))
  await wait(coins + " === '5'", 'account wallet after victory')
  await chrome.command('Page.reload', {}, tab)
  await wait(reward, 'saved achievement after reload')
  assert.equal(await evaluate(reward + '.textContent'), expected)
  await evaluate("document.querySelector('.wallet-strip a').click()")
  await wait("document.querySelector('.wallet-history')", 'wallet history')
  const matching = await evaluate("Array.from(document.querySelectorAll('.wallet-history li')).filter(row => row.textContent.includes('Достижение «Защитник столицы»')).map(row => row.querySelector('.wallet-amount').textContent)")
  assert.deepEqual(matching, ['+5'])
  const history = await request('/api/account/achievements')
  assert.equal(history.status, 200)
  assert.equal(history.body.achievements.length, 1, 'first victory creates one account receipt')
  const [receipt] = history.body.achievements
  assert.equal(receipt.code, 'capital_elite_victory')
  assert.equal(receipt.name, 'Защитник столицы')
  assert(Number.isFinite(Date.parse(receipt.earned_at)), 'real receipt contains a valid timestamp')
  await openProfile()
  await checkProfileReceipt(receipt)
  const switched = await request('/api/characters/active', 'PUT', { character_id: Number(otherCharacterId) })
  assert.equal(switched.status, 200)
  await openProfile()
  await checkProfileReceipt(receipt)
  await chrome.command('Page.reload', {}, tab)
  await wait(profileAchievements, 'private profile after reload with other character')
  await checkProfileReceipt(receipt)
  await open(otherLocationPath)
  await wait("document.querySelector('li[data-npc-id]')", 'other faction location')
  await checkPreviews(otherCharacterId, otherLocationId, otherNpcId, true)
  await chrome.command('Page.reload', {}, tab)
  await wait("document.querySelector('li[data-npc-id]')", 'saved account receipt after reload')
  await checkPreviews(otherCharacterId, otherLocationId, otherNpcId, true)
  await wait(coins + " === '5'", 'account wallet remains five across characters and reload')
  await open(`/characters/${otherCharacterId}`)
  await wait("document.querySelector('.character-identity')", 'public character profile')
  assert.equal(await evaluate(`Boolean(${profileAchievements})`), false, 'account achievement history stays private')
  assert.deepEqual(chrome.exceptions, [])
} finally {
  await chrome.close()
}
