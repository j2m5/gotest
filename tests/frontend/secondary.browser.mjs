import assert from 'node:assert/strict'
import { mkdir, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { launchChrome } from './helpers/chrome.mjs'

const [baseURL, browser, profile, cookieName, token, battleId] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const evaluate = expression => chrome.evaluate(tab, expression)
  const wait = (expression, label) => chrome.waitFor(tab, expression, label)
  await chrome.command('Network.setCookie', { name: cookieName, value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }, tab)
  await chrome.command('Page.navigate', { url: baseURL + '/profile' }, tab)
  await wait(`!!document.querySelector('[data-secondary-stat="alacrity_percent"]')`, 'alacrity in secondary statistics')
  const attributes = await evaluate(`fetch('/api/equipment?character_id=2',{headers:{'X-Account-ID':'1'}}).then(r=>r.json()).then(v=>v.attributes)`)
  assert(attributes.secondary.accuracy_percent > 100)
  assert(attributes.secondary.critical_chance > 5)
  assert.equal(attributes.total.alacrity, 160)
  assert(Math.abs(attributes.secondary.alacrity_percent - 1) < 0.000001)
  assert.equal(await evaluate(`Number(document.querySelector('[data-weapon-damage] dd').textContent)`), attributes.weapon_damage)
  assert(await evaluate(`document.querySelector('main').textContent.includes('Бонус урона Силы / технологий')`))
  assert(await evaluate(`document.querySelector('main').textContent.includes('Бонус лечения Силы / технологий')`))
  for (const key of Object.keys(attributes.secondary)) {
    const expected = attributes.secondary[key].toLocaleString('ru-RU', { maximumFractionDigits: 2 }) + '%'
    assert((await evaluate(`document.querySelector('[data-secondary-stat="${key}"]').textContent`)).includes(expected), key)
  }
  for (const width of [320, 480]) {
    await chrome.command('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: false }, tab)
    assert(await evaluate(`document.documentElement.scrollWidth<=document.documentElement.clientWidth`), `profile overflow ${width}`)
    if (process.env.CHARACTER_SCREENSHOT_DIR) {
      await mkdir(process.env.CHARACTER_SCREENSHOT_DIR, { recursive: true })
      const { data } = await chrome.command('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true }, tab)
      await writeFile(path.join(process.env.CHARACTER_SCREENSHOT_DIR, `secondary-profile-${width}.png`), Buffer.from(data, 'base64'))
    }
  }
  await chrome.command('Page.navigate', { url: baseURL + '/battle/' + battleId }, tab)
  await wait(`!!document.querySelector('.ability-bar button[aria-disabled=false]')`, 'ability ready')
  const loadout = await evaluate(`fetch('/api/abilities?character_id=2',{headers:{'X-Account-ID':'1'}}).then(r=>r.json())`)
  assert.equal(loadout.global_cooldown_ms, 1486)
  assert((await evaluate(`document.querySelector('.ability-bar').textContent`)).includes('Общий откат 1,486 с'), 'visible global cooldown')
  const special = loadout.abilities.find(a => a.cooldown_ms === 6000)
  assert.equal(special.effective_cooldown_ms, 5941)
  assert((await evaluate(`document.querySelector('[data-ability-id="${special.id}"]').textContent`)).includes('Откат: 5,941 с'))
  await evaluate(`document.querySelector('.ability-bar button').click()`)
  await wait(`document.querySelector('[data-event-outcome=critical]')?.textContent.includes('Критический удар')`, 'critical visible')
  const detail = await evaluate(`fetch('/api/battles/detail?battle_id=${battleId}&character_id=2',{headers:{'X-Account-ID':'1'}}).then(r=>r.json())`)
  assert.equal(detail.events.filter(e=>e.kind==='player_ability').length, 1)
  assert.equal(detail.events.find(e=>e.kind==='player_ability').outcome, 'critical')
  assert(!JSON.stringify(detail).includes('roll_seed'), 'seed must never be returned to browser')
  await chrome.command('Page.reload', {}, tab)
  await wait(`document.querySelector('[data-event-outcome=critical]')?.textContent.includes('Критический удар')`, 'persisted outcome after reload')
  assert(await evaluate(`document.documentElement.scrollWidth<=document.documentElement.clientWidth`), 'battle overflow')
  assert.deepEqual(chrome.exceptions, [])
  console.log('PASS secondary: profile percentages match API, narrow layouts, real critical action, persisted outcome after reload, seed privacy')
} finally { await chrome.close() }
