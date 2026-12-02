import assert from 'node:assert/strict'
import { launchChrome } from './helpers/chrome.mjs'

const [
  base, browser, profile, cookie, token, planetId, locationId,
  attackerNPC, defenderNPC, attackerAbility, defenderAbility, scenario,
] = process.argv.slice(2)
const targetPath = `/galaxy/planets/${planetId}/locations/${locationId}`
const card = "document.querySelector('[data-invasion]')"
const progress = card + "?.querySelector('progress')"
const chrome = await launchChrome(browser, profile)

try {
  const { sessionId: tab } = await chrome.newTab()
  const evaluate = expression => chrome.evaluate(tab, expression)
  const wait = (expression, label) => chrome.waitFor(tab, expression, label)
  const open = path => chrome.command('Page.navigate', { url: base + path }, tab)
  const cardText = () => evaluate(card + '.textContent')

  async function request(path, method = 'GET', body) {
    const options = { method, headers: { 'Content-Type': 'application/json' } }
    if (body !== undefined) options.body = JSON.stringify(body)
    return evaluate(`(async () => {
      const response = await fetch(${JSON.stringify(path)}, ${JSON.stringify(options)})
      return { status: response.status, body: await response.json() }
    })()`)
  }

  async function flyToManaan() {
    await evaluate(card + ".querySelector('button').click()")
    await wait("document.querySelector('.world-position')?.dataset.planetCode === 'manaan'", 'arrival on Manaan')
  }

  async function winAgainst(npcID, abilityID, targetName) {
    await wait(card + "?.querySelector('a')", 'direct link to the invasion target')
    assert.equal(await evaluate(card + ".querySelector('a').getAttribute('href')"), targetPath)
    await evaluate(card + ".querySelector('a').click()")
    await wait(`location.pathname === ${JSON.stringify(targetPath)}`, 'invasion location open')

    const attack = `document.querySelector('[data-attack-npc="${npcID}"]:not(:disabled)')`
    await wait(attack, targetName)
    assert((await evaluate(attack + ".closest('li').textContent")).includes(targetName))
    await evaluate(attack + '.click()')
    const ability = `document.querySelector('[data-ability-id="${abilityID}"][aria-disabled=false]')`
    await wait(ability, 'combat ability ready')
    await evaluate(ability + '.click()')
    await wait("document.querySelector('[data-battle-status=won]')", 'victory over the selected target')
    await open('/galaxy')
  }

  async function checkOutcome(status, message) {
    await wait(`${card}?.dataset.invasionStatus === ${JSON.stringify(status)}`, 'server outcome')
    const summary = await cardText()
    assert(summary.includes(message))
    assert(!summary.includes('Цель —'), 'a finished operation hides its current target')
    assert(!/[+−]1/.test(summary), 'a finished operation hides scoring instructions')
    assert.equal(await evaluate(card + ".querySelector('button, a')"), null)
    assert.equal(await evaluate(card + ".querySelectorAll('progress, time').length"), 2)
  }

  async function checkRefreshPreservesSearch() {
    const refreshed = chrome.nextEvent(tab, 'Network.responseReceived',
      event => event.response.url.includes('/api/world/navigation'))
    await evaluate(`(() => {
      const input = document.querySelector('#planet-search')
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(input, 'Ма')
      input.dispatchEvent(new Event('input', { bubbles: true }))
      input.focus()
      input.setSelectionRange(1, 2)
      window.invasionInput = input
      window.dispatchEvent(new Event('focus'))
    })()`)
    await refreshed
    await evaluate('new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
    const search = await evaluate(`(() => {
      const input = document.querySelector('#planet-search')
      return {
        sameNode: input === window.invasionInput,
        focused: document.activeElement === input,
        value: input.value,
        selection: [input.selectionStart, input.selectionEnd],
      }
    })()`)
    assert.deepEqual(search, { sameNode: true, focused: true, value: 'Ма', selection: [1, 2] })
  }

  await chrome.command('Network.setCookie', { name: cookie, value: token, url: base, httpOnly: true, sameSite: 'Lax' }, tab)
  await open('/galaxy')
  await wait(card, 'Republic invasion card')
  assert.equal(await evaluate("document.querySelector('[data-major-order]')?.dataset.majorOrder"), 'browser_unrelated',
    'a separate active major order remains visible')
  const response = await request('/api/world/navigation?character_id=2')
  assert.equal(response.status, 200)
  const { invasion, destinations } = response.body
  assert.equal(invasion.role, 'attacker')
  assert.equal(destinations.find(item => String(item.planet_id) === planetId).reason, 'invasion')
  assert.equal(await evaluate(card + ".querySelectorAll('progress').length"), 1)
  assert.equal(await evaluate(progress + '.max'), 12)
  assert.equal(await evaluate(card + ".querySelector('time').dateTime"), invasion.ends_at)
  const instructions = await cardText()
  for (const label of [invasion.attacker.name, invasion.defender.name, '«Боец имперского гарнизона»',
    invasion.location_name, '+1', '−1', '0', '12', 'Вы атакуете.']) {
    assert(instructions.includes(label), label)
  }
  await chrome.command('Emulation.setDeviceMetricsOverride', { width: 320, height: 740, deviceScaleFactor: 1, mobile: true }, tab)
  assert.equal(await evaluate('document.documentElement.scrollWidth <= innerWidth'), true)
  await flyToManaan()

  if (scenario === 'expiry') {
    await checkOutcome('repelled', invasion.defender.name + ' удержала планету')
  } else {
    await winAgainst(attackerNPC, attackerAbility, 'Боец имперского гарнизона')
    const expectedProgress = scenario === 'capture' ? 12 : 1
    await wait(`${progress}?.value === ${expectedProgress}`, 'shared attack progress')
    if (scenario === 'capture') {
      await checkOutcome('captured', invasion.attacker.name + ' захватила планету')
    } else {
      await checkRefreshPreservesSearch()
      const selection = await request('/api/characters/active', 'PUT', { character_id: 1 })
      assert.equal(selection.status, 200)
      await open('/galaxy')
      await wait(card, 'Imperial defense objectives')
      assert.equal(await evaluate("Boolean(document.querySelector('[data-major-order]'))"), false,
        'the previous conquest of this planet is hidden')
      const defense = await cardText()
      assert(defense.includes('Вы обороняете планету.'))
      assert(defense.includes('«Республиканский десантник»'))
      await flyToManaan()
      await winAgainst(defenderNPC, defenderAbility, 'Республиканский десантник')
      await wait(progress + '?.value === 0', 'defense removes the point gained by the attacker')
      assert.equal(await evaluate(card + '.dataset.invasionStatus'), 'active')
    }
  }
  await chrome.command('Page.reload', {}, tab)
  await wait(card, 'invasion persists after reload')
  assert.deepEqual(chrome.exceptions, [])
} finally {
  await chrome.close()
}
