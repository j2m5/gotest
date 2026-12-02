import assert from 'node:assert/strict'
import { setTimeout as delay } from 'node:timers/promises'
import { launchChrome } from './helpers/chrome.mjs'

// The Go fixture supplies two independent Republic accounts, both at the same
// Manaan location, a low-health hostile outpost and a healthy garrison guard.
const [base, binary, profile, cookie, token, planetId, locationId, outpostId, guardId, allyToken, allyCharacterId, basicAbilityId] = process.argv.slice(2)
const primaryCharacterId = 2
const listPath = `/galaxy/planets/${planetId}/locations`
const detailPath = `${listPath}/${locationId}`
const card = `[data-outpost-id="${outpostId}"]`
const strike = `[data-strike-outpost="${outpostId}"]`
const chrome = await launchChrome(binary, profile)
const traffic = []
chrome.on(event => {
  if (event.method !== 'Network.requestWillBeSent') return
  const request = event.params.request
  if (request.method === 'POST' && /\/api\/(world\/outposts\/strike|battles\/(start|use))$/.test(request.url)) {
    traffic.push({ tab: event.sessionId, url: request.url, body: JSON.parse(request.postData) })
  }
})
const writes = tab => traffic.filter(item => item.tab === tab && item.url.endsWith('/outposts/strike'))
async function open(tab, path) { await chrome.command('Page.navigate', { url: base + path }, tab) }
async function click(tab, selector) {
  await chrome.waitFor(tab, `(() => { const button = document.querySelector(${JSON.stringify(selector)}); if (!button || button.disabled || button.getAttribute('aria-disabled') === 'true') return false; button.click(); return true })()`, `click ${selector}`)
}
async function clickText(tab, text) {
  await chrome.waitFor(tab, `(() => { const button = [...document.querySelectorAll('button')].find(item => item.textContent.trim() === ${JSON.stringify(text)}); if (!button || button.disabled) return false; button.click(); return true })()`, `click ${text}`)
}
async function request(tab, path) {
  return chrome.evaluate(tab, `(async () => { const response = await fetch(${JSON.stringify(path)}); return { status: response.status, body: await response.json() } })()`)
}
async function catalog(tab, characterId) {
  const result = await request(tab, `/api/world/outposts?character_id=${characterId}&planet_id=${planetId}`)
  assert.equal(result.status, 200)
  return result.body.outposts
}
async function createPlayer(sessionToken) {
  const { sessionId } = await chrome.newTab()
  await chrome.command('Network.setCookie', { name: cookie, value: sessionToken, url: base, httpOnly: true, sameSite: 'Lax' }, sessionId)
  return sessionId
}

try {
  const primary = await createPlayer(token)
  await open(primary, listPath)
  await chrome.waitFor(primary, "document.querySelectorAll('[data-outpost-id]').length === 5", 'five playable outposts in planet locations')
  const initial = await catalog(primary, primaryCharacterId)
  const target = initial.find(item => String(item.id) === outpostId)
  assert(target?.can_attack && target.assault_key)
  for (const difficulty of ['easy', 'medium', 'hard']) assert(initial.some(item => item.difficulty === difficulty))
  assert.equal(await chrome.evaluate(primary, "document.querySelectorAll('[data-strike-outpost]').length"), 0, 'the location catalog does not submit remote strikes')
  await chrome.command('Emulation.setDeviceMetricsOverride', { width: 320, height: 740, deviceScaleFactor: 1, mobile: true }, primary)
  assert.equal(await chrome.evaluate(primary, 'document.documentElement.scrollWidth <= innerWidth'), true, 'compact mobile catalog')
  await open(primary, detailPath)
  await chrome.waitFor(primary, `document.querySelector(${JSON.stringify(strike)}) && !document.querySelector(${JSON.stringify(strike)}).disabled`, 'strike at physically current location')
  const description = await chrome.evaluate(primary, `document.querySelector(${JSON.stringify(card)}).textContent`)
  for (const label of ['Контроль:', 'Прочность форпоста:', 'Гарнизон:', 'опыта', 'кредитов', '5 энергии']) assert(description.includes(label), label)

  // A normal catalog/focus refresh keeps the focused action's DOM node.
  const refreshed = chrome.nextEvent(primary, 'Network.responseReceived', event => event.response.url.includes('/api/world/outposts?'))
  await chrome.evaluate(primary, `window.outpostFocused = document.querySelector(${JSON.stringify(strike)}); window.outpostFocused.focus(); window.dispatchEvent(new Event('focus'))`)
  await refreshed
  await chrome.evaluate(primary, 'new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
  assert.equal(await chrome.evaluate(primary, `document.activeElement === window.outpostFocused && window.outpostFocused === document.querySelector(${JSON.stringify(strike)})`), true, 'polling preserves action focus')

  // Let the first hit commit, then drop only its response. Page reload must
  // retain the command and never automatically apply a second hit.
  const paused = chrome.nextEvent(primary, 'Fetch.requestPaused')
  await chrome.command('Fetch.enable', { patterns: [{ urlPattern: '*/api/world/outposts/strike', requestStage: 'Response' }] }, primary)
  await click(primary, strike)
  const lost = await paused
  assert.equal(lost.responseStatusCode, 200, 'first strike committed')
  const original = JSON.parse(lost.request.postData)
  assert.equal(original.assault_key, target.assault_key)
  const afterHit = (await catalog(primary, primaryCharacterId)).find(item => String(item.id) === outpostId)
  assert(afterHit.hp < target.hp && afterHit.hp > 0, 'one hit damages but does not capture')
  await chrome.command('Fetch.failRequest', { requestId: lost.requestId, errorReason: 'ConnectionClosed' }, primary)
  await chrome.command('Fetch.disable', {}, primary)
  await chrome.waitFor(primary, "document.body.innerText.includes('Проверить результат удара')", 'explicit uncertain strike retry')
  await chrome.command('Page.reload', {}, primary)
  await chrome.waitFor(primary, "document.body.innerText.includes('Проверить результат удара')", 'uncertain request survives reload')
  assert.equal(writes(primary).length, 1, 'reload does not resend a strike')
  await clickText(primary, 'Проверить результат удара')
  await chrome.waitFor(primary, "document.body.innerText.includes('Результат прежнего удара.')", 'replayed receipt visibly acknowledged')
  assert.deepEqual(writes(primary).at(-1).body, original, 'manual retry keeps full request and original assault round')
  assert.equal((await catalog(primary, primaryCharacterId)).find(item => String(item.id) === outpostId).hp, afterHit.hp, 'receipt replay adds no damage')
  assert.equal(await chrome.evaluate(primary, 'document.documentElement.scrollWidth <= innerWidth'), true, 'compact mobile strike result')

  const ally = await createPlayer(allyToken)
  await open(ally, detailPath)
  await chrome.waitFor(ally, `document.querySelector(${JSON.stringify(strike)}) && !document.querySelector(${JSON.stringify(strike)}).disabled`, 'second ally can join the shared assault')
  await chrome.waitFor(ally, "document.querySelector('[data-currency=credits]')", 'ally wallet baseline')
  const allyCredits = await chrome.evaluate(ally, "document.querySelector('[data-currency=credits]').dataset.amount")
  await click(primary, `[data-attack-npc="${guardId}"]`)
  await chrome.waitFor(primary, "document.querySelector('[data-battle-status=active]')", 'ordinary guard battle')
  const start = traffic.find(item => item.tab === primary && item.url.endsWith('/battles/start'))
  assert.equal(start.body.outpost_assault_key, original.assault_key, 'guard starts with displayed assault round')
  if (basicAbilityId) {
    await click(primary, `[data-ability-id="${basicAbilityId}"]`)
    await chrome.waitFor(primary, "document.querySelector('[data-event-kind=player_ability]')", 'legal guard damage before surrender')
  }
  for (let attempt = 0; attempt < 8; attempt++) {
    const current = (await catalog(ally, Number(allyCharacterId))).find(item => String(item.id) === outpostId)
    if (!current.can_attack) break
    await delay(1600)
    const response = chrome.nextEvent(ally, 'Network.responseReceived', event => event.response.url.endsWith('/api/world/outposts/strike'))
    await click(ally, strike)
    const accepted = await response
    assert([200, 409].includes(accepted.response.status))
  }
  await chrome.waitFor(ally, "document.body.innerText.includes('Форпост захвачен.')", 'visible capture by another contributor')
  await chrome.waitFor(ally, `BigInt(document.querySelector('[data-currency=credits]')?.dataset.amount ?? '0') >= ${BigInt(allyCredits) + BigInt(target.capture_credits)}n`, 'capture reward reaches visible wallet without focus or reload')
  await chrome.waitFor(primary, "document.querySelector('[data-battle-status=surrendered]')", 'guard capitulates after shared capture')
  assert((await chrome.evaluate(primary, 'document.body.innerText')).includes('Гарнизон капитулировал'))
  assert.equal(await chrome.evaluate(primary, "document.querySelector('[data-combat-return]').getAttribute('href')"), detailPath)
  await click(primary, '[data-combat-return]')
  await chrome.waitFor(primary, `location.pathname === ${JSON.stringify(detailPath)} && document.querySelector(${JSON.stringify(card)})?.dataset.outpostAttackable === 'false'`, 'return to captured location')
  assert.equal(await chrome.evaluate(primary, `document.querySelector(${JSON.stringify(strike)})`), null, 'friendly outpost cannot be attacked')
  assert((await chrome.evaluate(primary, `document.querySelector(${JSON.stringify(card)}).textContent`)).includes('Форпост контролирует ваша фракция.'), 'friendly owner explains why there is no strike')
  const captured = (await catalog(primary, primaryCharacterId)).find(item => String(item.id) === outpostId)
  assert.equal(captured.owner.code, 'galactic_republic')
  assert.equal(captured.can_attack, false)
  await chrome.command('Page.reload', {}, primary)
  await chrome.waitFor(primary, `document.querySelector(${JSON.stringify(card)})?.dataset.outpostAttackable === 'false'`, 'capture persists after reload')
  assert.equal(await chrome.evaluate(primary, `document.querySelector(${JSON.stringify(strike)})`), null)
  await open(primary, '/galaxy')
  const invasionCard = "document.querySelector('[data-invasion]')"
  await chrome.waitFor(primary, invasionCard + "?.querySelector('progress')", 'invasion scale after taking the dispatch post')
  const score = await chrome.evaluate(primary, invasionCard + ".querySelector('progress').value")
  assert(Math.abs(score - 4 / 9) < 1e-9, `one easy post contributes 4/9 to the shared scale, got ${score}`)
  assert((await chrome.evaluate(primary, invasionCard + '.textContent')).includes('0,44 из 12'), 'fractional score is readable on the galaxy screen')
  assert.equal(await chrome.evaluate(primary, 'document.documentElement.scrollWidth <= innerWidth'), true, 'invasion breakdown fits on mobile')
  assert.deepEqual(chrome.exceptions, [])
  console.log('PASS five outposts, mobile layout, focus, same-key replay across reload, guard assault echo, shared capture, surrendered battle and friendly immunity')
} finally {
  await chrome.close()
}
