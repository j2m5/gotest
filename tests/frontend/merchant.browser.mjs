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
  const click = text => evaluate(`(() => {const e=[...document.querySelectorAll('button,a')].find(e=>e.textContent.trim()===${JSON.stringify(text)});if(!e||e.disabled)throw Error('Unavailable button');e.click()})()`)
  const purchases = []
  chrome.on(event => {
    if (event.sessionId === tab && event.method === 'Network.requestWillBeSent' && event.params.request.url.endsWith('/api/merchant/purchase')) purchases.push(JSON.parse(event.params.request.postData))
  })
  await chrome.command('Network.setCookie', { name: cookieName, value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }, tab)
  await chrome.command('Page.navigate', { url: baseURL + '/game' }, tab)
  await wait(`!!document.querySelector('main a[href="/merchant"]')`, 'merchant home link')
  assert(await evaluate(`!!document.querySelector('main a[href="/inventory"]')`))
  await click('Торговец')
  await wait(`document.querySelectorAll('.item-list > li').length===5 && [...document.querySelectorAll('.item-card button')].every(b=>!b.disabled)`, 'merchant loaded')
  assert.equal(await evaluate(`document.querySelector('.wallet-strip [data-currency="credits"]').dataset.amount`), '100')
  await wait(`[...document.querySelectorAll('main img')].every(i=>i.complete&&i.naturalWidth>0)`, 'merchant images')
  const fieldChest = await evaluate(`document.querySelector('img[src="/images/items/sith_warrior_field_chest.png"]')?.closest('.item-card')?.textContent`)
  assert(fieldChest?.includes('Требуемый уровень: 7') && fieldChest.includes('20 кредитов'), 'level-seven chest and price are visible')
  for (const width of [320, 480]) {
    await chrome.command('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: false }, tab)
    assert(await evaluate(`document.documentElement.scrollWidth<=document.documentElement.clientWidth`), `merchant overflow ${width}`)
    if (process.env.CHARACTER_SCREENSHOT_DIR) {
      await mkdir(process.env.CHARACTER_SCREENSHOT_DIR, { recursive: true })
      const { data } = await chrome.command('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true }, tab)
      await writeFile(path.join(process.env.CHARACTER_SCREENSHOT_DIR, `merchant-${width}.png`), Buffer.from(data, 'base64'))
    }
  }
  // Let the transaction commit, then lose the response in transit.
  const paused = chrome.nextEvent(tab, 'Fetch.requestPaused')
  await chrome.command('Fetch.enable', { patterns: [{ urlPattern: '*/api/merchant/purchase', requestStage: 'Response' }] }, tab)
  await evaluate(`(() => { const armor=[...document.querySelectorAll('.item-card')].find(card=>card.querySelector('h2')?.textContent==='Походная броня послушника'); armor.querySelector('button').click();armor.querySelector('button').click() })()`)
  const held = await paused
  assert.equal(held.responseStatusCode, 200)
  await chrome.command('Fetch.failRequest', { requestId: held.requestId, errorReason: 'Failed' }, tab)
  await chrome.command('Fetch.disable', {}, tab)
  await wait(`document.querySelector('main')?.textContent.includes('Ответ о покупке не получен')`, 'uncertain purchase feedback')
  assert.equal(purchases.length, 1, 'double click does not duplicate command')
  await chrome.command('Page.reload', {}, tab)
  await wait(`[...document.querySelectorAll('button')].some(b=>b.textContent==='Проверить покупку'&&!b.disabled)`, 'persisted command after reload')
  assert.equal(purchases.length, 1, 'reload does not automatically repeat payment')
  await click('Проверить покупку')
  await wait(`document.querySelector('main')?.textContent.includes('Покупка подтверждена') && document.querySelector('.wallet-strip [data-currency="credits"]')?.dataset.amount==='70'`, 'safe purchase replay and balance refresh')
  assert.equal(purchases.length, 2)
  assert.deepEqual(purchases[1], purchases[0], 'manual retry keeps original id and payload')
  assert.equal(await evaluate(`sessionStorage.getItem('merchant-purchase:1:1')`), null)
  await click('Инвентарь')
  await wait(`location.pathname==='/inventory'&&document.querySelectorAll('.item-list > li').length===20`, 'inventory first page')
  assert(await evaluate(`document.querySelector('.item-list > li').textContent.includes('Походная броня послушника')`))
  await click('Показать ещё')
  await wait(`document.querySelectorAll('.item-list > li').length===22`, 'inventory second page')
  const ids = await evaluate(`[...document.querySelectorAll('.item-list > li')].map(e=>e.dataset.itemId)`)
  assert.equal(new Set(ids).size, 22)
  assert(await evaluate(`document.documentElement.scrollWidth<=document.documentElement.clientWidth`), 'inventory overflow')
  await click('Обновить инвентарь')
  await wait(`document.querySelectorAll('.item-list > li').length===20`, 'inventory refresh')
  assert.equal(await evaluate(`fetch('/api/characters/active',{method:'PUT',headers:{'Content-Type':'application/json','X-Account-ID':'1'},body:'{"character_id":2}'}).then(r=>r.status)`), 200)
  await evaluate(`window.dispatchEvent(new Event('focus'))`)
  await wait(`document.querySelector('main')?.textContent.includes('Инвентарь пока пуст')`, 'other character has empty inventory')
  await click('К торговцу')
  await wait(`document.querySelector('.item-card button') && document.querySelector('.wallet-strip [data-currency="credits"]')?.dataset.amount==='0'`, 'other character merchant')
  assert(await evaluate(`[...document.querySelectorAll('.item-card button')].every(b=>b.disabled)`), 'insufficient balance prevents purchase')
  assert.deepEqual(chrome.exceptions, [])
  console.log('PASS merchant: class offers, images, mobile layout, lost response/reload/manual replay, exact debit, inventory pagination and character isolation')
} finally { await chrome.close() }
