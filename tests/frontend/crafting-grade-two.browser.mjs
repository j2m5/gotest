import assert from 'node:assert/strict'
import { launchChrome } from './helpers/chrome.mjs'

const [base, browser, profile, cookie, token] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const run = script => chrome.evaluate(tab, script)
  const wait = (script, message) => chrome.waitFor(tab, script, message)
  const click = async selector => {
    const element = 'document.querySelector(' + JSON.stringify(selector) + ')'
    await wait(element + ' && !' + element + '.disabled', selector)
    await run(element + '.click()')
  }
  await chrome.command('Network.setCookie', { name: cookie, value: token, url: base, httpOnly: true, sameSite: 'Lax' }, tab)
  await chrome.command('Page.navigate', { url: base + '/crafting?tab=trainer' }, tab)
  const recipe = "Array.from(document.querySelectorAll('li')).find(li => li.querySelector('strong')?.textContent === 'Тактический световой меч МК-I')"
  await wait(recipe, 'level fifteen weapon at the trainer')
  const description = await run(recipe + '.textContent')
  assert.match(description, /Грейд 2/)
  assert.match(description, /Навык 2/)
  assert.match(description, /15 кр\./)
  await run(recipe + '.querySelector("button").click()')
  await wait(recipe + '.textContent.includes("Изучен")', 'learn level fifteen weapon')
  await click('[data-craft-tab="missions"]')
  const missions = 'document.querySelector(\'[aria-label="Ресурсные миссии"]\')'
  const completed = 'document.querySelector(\'[aria-label="Завершённые работы"]\')'
  await wait(missions, 'resource missions')
  const text = await run(missions + '.innerText')
  assert.equal(text.match(/Шанс схемы — 5% · Попытка 1 из 20/g)?.length, 2)
  assert.equal(text.match(/Схема гарантирована/g)?.length, 2)
  await click('[data-start-mission="Кристалл некстор"]')
  await wait(completed + "?.textContent.includes('Кристалл некстор × 4')", 'first grade two material')
  assert.match(await run(completed + '.innerText'), /Новая схема/)
  const after = await run(missions + '.innerText')
  assert.doesNotMatch(after, /Схема гарантирована/)
  assert.equal(after.match(/Шанс схемы — 5% · Попытка 1 из 20/g)?.length, 2)
  await click('[data-start-mission="Марилит"]')
  await wait(completed + "?.textContent.includes('Марилит × 4')", 'second grade two material')
  await click('[data-craft-tab="recipes"]')
  const weapon = '[data-craft-item="craft_artifice_grade2_trainer_sith_warrior"]'
  const panel = 'document.querySelector(' + JSON.stringify(weapon) + ')?.closest("section")'
  await wait(panel, 'mixed-grade recipe available')
  assert.match(await run(panel + '.innerText'), /Огненный самоцвет.*2 из 1/)
  await click(weapon)
  await wait("document.querySelector('main').textContent.includes('Дуэльный меч легионера МК-I × 1')", 'completed level fifteen weapon')
  await click('[data-craft-tab="materials"]')
  const materialList = "document.querySelector('[aria-label=\"Материалы в запасе\"]')"
  await wait(materialList, 'warehouse after spending both grades')
  for (const [material, grade] of [['Огненный самоцвет', 1], ['Марилит', 2]]) {
    const row = 'Array.from(' + materialList + ".querySelectorAll('li')).find(li => li.textContent.includes(" + JSON.stringify(material) + '))'
    assert.match(await run(row + '.textContent'), new RegExp('Грейд ' + grade))
  }
  assert.deepEqual(chrome.exceptions, [])
} finally {
  await chrome.close()
}
