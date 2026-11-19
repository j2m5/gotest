import assert from 'node:assert/strict'
import { mkdir, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { launchChrome } from './helpers/chrome.mjs'

const [baseURL, browser, profile, cookieName, token] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const evaluate = expression => chrome.evaluate(tab, expression)
  const wait = (expression, label) => chrome.waitFor(tab, expression, label)
  const click = text => evaluate(`(() => {const e=[...document.querySelectorAll('main button,main a')].find(e=>e.textContent.trim()===${JSON.stringify(text)});if(!e||e.disabled)throw Error('Unavailable: '+${JSON.stringify(text)});e.click()})()`)
  const writes = []
  chrome.on(event => {
    if (event.sessionId === tab && event.method === 'Network.requestWillBeSent' && event.params.request.url.endsWith('/api/equipment') && event.params.request.method === 'PUT') writes.push(JSON.parse(event.params.request.postData))
  })
  await chrome.command('Network.setCookie', { name: cookieName, value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }, tab)
  await chrome.command('Page.navigate', { url: baseURL + '/merchant' }, tab)
  await wait(`document.querySelectorAll('.item-list > li').length===4 && [...document.querySelectorAll('.item-card button')].every(b=>!b.disabled)`, 'merchant ready')
  await evaluate(`[...document.querySelectorAll('.item-card')].find(card=>card.querySelector('h2')?.textContent==='Походная броня послушника').querySelector('button').click()`)
  await wait(`document.querySelector('.wallet-strip [data-currency="credits"]')?.dataset.amount==='70'`, 'purchase committed')
  await click('Инвентарь')
  await wait(`document.querySelectorAll('.item-list > li').length===2 && [...document.querySelectorAll('.item-card button')].every(b=>!b.disabled)`, 'inventory equip actions ready')

  // Lose an equip response after commit: refresh must discover it without another PUT.
  const paused = chrome.nextEvent(tab, 'Fetch.requestPaused')
  await chrome.command('Fetch.enable', { patterns: [{ urlPattern: '*/api/equipment', requestStage: 'Response' }] }, tab)
  await evaluate(`document.querySelector('.item-list > li button').click();document.querySelector('.item-list > li button').click()`)
  const held = await paused
  assert.equal(held.responseStatusCode, 200)
  await chrome.command('Fetch.failRequest', { requestId: held.requestId, errorReason: 'Failed' }, tab)
  await chrome.command('Fetch.disable', {}, tab)
  await wait(`document.querySelector('main').textContent.includes('Ответ об изменении не получен') && document.querySelector('.item-list > li').textContent.includes('Надето')`, 'uncertain response reconciled')
  assert.equal(writes.length, 1, 'no double click or automatic write retry')
  await click('Экипировка')
  await wait(`document.querySelectorAll('[data-equipment-slot]').length===14 && !!document.querySelector('[data-equipment-slot="chest"] button:not(:disabled)')`, 'all slots and equipped chest')
  assert(await evaluate(`document.querySelector('[data-equipment-slot="chest"]').textContent.includes('Походная броня послушника')`))
  for (const width of [320, 480]) {
    await chrome.command('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: false }, tab)
    assert(await evaluate(`document.documentElement.scrollWidth<=document.documentElement.clientWidth`), `equipment overflow ${width}`)
    if (process.env.CHARACTER_SCREENSHOT_DIR) {
      await mkdir(process.env.CHARACTER_SCREENSHOT_DIR, { recursive: true })
      const { data } = await chrome.command('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true }, tab)
      await writeFile(path.join(process.env.CHARACTER_SCREENSHOT_DIR, `equipment-${width}.png`), Buffer.from(data, 'base64'))
    }
  }
  await click('Профиль')
  await wait(`document.querySelector('main').textContent.includes('240 / 240') && !!document.querySelector('section[aria-label="Характеристики экипировки"]')`, 'profile effective maximum')
  assert(await evaluate(`document.querySelector('section[aria-label="Характеристики экипировки"]').textContent.includes('(10 + 8 от вещей)')`))
  await click('Инвентарь')
  await wait(`document.querySelectorAll('.item-list > li').length===2 && !!document.querySelector('.item-card button:not(:disabled)')`, 'replacement ready')
  await click('Надеть')
  await wait(`document.querySelector('main').textContent.includes('Предмет надет.') && document.querySelectorAll('.item-list > li').length===2 && document.querySelectorAll('.item-card a[href="/equipment"]').length===1`, 'replacement saved')
  await chrome.command('Page.reload', {}, tab)
  await wait(`document.querySelectorAll('.item-list > li').length===2 && !!document.querySelector('.item-card button:not(:disabled)')`, 'inventory reload')
  await click('Экипировка')
  await wait(`!!document.querySelector('[data-equipment-slot="chest"] button:not(:disabled)')`, 'replacement persisted')
  await click('Профиль')
  await wait(`document.querySelector('main').textContent.includes('268 / 268')`, 'replacement maximum')
  await click('Экипировка')
  await wait(`!!document.querySelector('[data-equipment-slot="chest"] button:not(:disabled)')`, 'unequip ready')
  await click('Снять')
  await wait(`document.querySelector('[data-equipment-slot="chest"]').textContent.includes('Пусто')`, 'unequipped')
  assert.equal(writes.length, 3)
  await click('Профиль')
  await wait(`document.querySelector('main').textContent.includes('100 / 100')`, 'base maximum restored')
  await click('Инвентарь')
  await wait(`document.querySelectorAll('.item-list > li').length===2`, 'owned items retained')
  assert.equal(await evaluate(`fetch('/api/characters/active',{method:'PUT',headers:{'Content-Type':'application/json','X-Account-ID':'1'},body:'{"character_id":2}'}).then(r=>r.status)`), 200)
  await evaluate(`window.dispatchEvent(new Event('focus'))`)
  await wait(`document.querySelectorAll('.item-list > li').length===1 && document.querySelector('main').textContent.includes('Требуется уровень 10')`, 'other character level requirement')
  assert(await evaluate(`document.querySelector('.item-card button').disabled`))
  assert.equal(writes.length, 3, 'switching character does not replay equipment writes')
  assert.deepEqual(chrome.exceptions, [])
  console.log('PASS equipment: purchase/equip, lost response without retry, 14 slots, mobile layout, totals, replace/reload/unequip, inventory and character isolation')
} finally { await chrome.close() }
