import assert from 'node:assert/strict'
import { launchChrome } from './helpers/chrome.mjs'

const [baseURL, browser, profile, cookieName, token, locationID, spawnID] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const run = script => chrome.evaluate(tab, script)
  const wait = (script, label) => chrome.waitFor(tab, script, label)
  const go = path => chrome.command('Page.navigate', { url: baseURL + path }, tab)
  const click = async selector => {
    const node = "document.querySelector(" + JSON.stringify(selector) + ")"
    await wait(node + " && !" + node + ".disabled", selector)
    await run(node + ".click()")
  }
  const hasText = text => 'document.querySelector("main")?.innerText.includes(' + JSON.stringify(text) + ')'
  const switchTo = id => run(`fetch('/api/characters/active',{method:'PUT',headers:{'Content-Type':'application/json','X-Account-ID':'1'},body:JSON.stringify({character_id:${id}})}).then(r=>r.status)`)
  await chrome.command('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true }, tab)
  await chrome.command('Network.setCookie', { name: cookieName, value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }, tab)
  await go('/game')
  await click('main a[href="/crafting"]')
  await click('[data-train-profession="artifice"]')
  await click('[data-train-profession="archaeology"]')
  await click('[data-train-profession="treasure_hunting"]')
  await click('[data-train-recipe]')
  await wait(hasText('Рецепт изучен'), 'basic recipe learned')
  const planet = await run("fetch('/api/world/navigation?character_id=1',{headers:{'X-Account-ID':'1'}}).then(r=>r.json()).then(data=>data.position.planet.id)")
  await click('[data-craft-tab="missions"]')
  await click('[data-start-mission="Кристалл рубат"]')
  await wait('document.querySelector("[data-craft-active]")', 'active server timer')
  await wait(hasText('бой с противником и штурм форпоста недоступны'), 'visible combat restriction')
  await go(`/galaxy/planets/${planet}/locations/${Number(locationID)}`)
  await click(`[data-attack-npc="${Number(spawnID)}"]`)
  await wait(hasText('Персонаж занят ремеслом'), 'NPC screen explains why combat is unavailable')
  assert.equal(await switchTo(2),200)
  await go('/crafting')
  await wait("document.querySelector('[data-craft-character=\\\"2\\\"]')", 'alternate character workshop')
  assert.equal(await run('!!document.querySelector("[data-craft-active]")'),false)
  assert.equal(await switchTo(1),200)
  await go('/crafting?tab=missions')
  await wait(hasText('Новая схема'), 'offline completion and discovery')
  await click('[data-start-mission="Огненный самоцвет"]')
  await wait(hasText('Огненный самоцвет × 2'), 'second delivery')
  await click('[data-craft-tab="recipes"]')
  await click('[data-craft-item="craft_artifice_trainer_sith_warrior"]')
  await wait(hasText('Штурмовой меч воина МК-I × 1'), 'item delivered')
  assert.equal(await run('document.documentElement.scrollWidth <= window.innerWidth'),true)
  await click('main a[href="/inventory"]')
  await click('.equipment-choice button')
  await wait(hasText('Надето: Основная рука'), 'crafted item equipped')
  await go('/crafting?tab=recipes')
  await wait('document.querySelector("[data-craft-item=craft_artifice_trainer_sith_warrior]")', 'basic recipe ready')
  await run(`(() => {
    const select = document.querySelector('[data-craft-item=craft_artifice_trainer_sith_warrior]').closest('section').querySelector('select')
    select.value = Array.from(select.options).find(option => option.textContent.includes('консул')).value
    select.dispatchEvent(new Event('change', { bubbles: true }))
  })()`)
  await click('[data-craft-item="craft_artifice_trainer_jedi_consular"]')
  await wait(hasText('Световой меч консула МК-I × 1'), 'selected class variant delivered')
  assert.deepEqual(chrome.exceptions,[])
} finally {
  await chrome.close()
}
