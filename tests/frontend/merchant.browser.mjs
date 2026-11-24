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
  await wait(`document.querySelector('.item-card button:not(:disabled)')`, 'merchant loaded')
  const catalog = await evaluate(`fetch('/api/merchant?character_id=1',{headers:{'X-Account-ID':'1'}}).then(r=>r.json())`)
  const fieldWeapon = catalog.offers.find(offer => offer.template.code === 'sith_warrior_field_weapon_15')
  const swiftWeapon = catalog.offers.find(offer => offer.template.code === 'sith_warrior_swift_weapon_15')
  assert(swiftWeapon, 'own-class level-fifteen speed weapon is offered')
  assert(fieldWeapon, 'own-class level-fifteen damage weapon remains offered')
  assert.equal(catalog.offers.length, 7)
  assert.equal(await evaluate(`document.querySelectorAll('.item-list > li').length`), 7)
  assert(catalog.offers.every(offer => offer.template.class_id === swiftWeapon.template.class_id && offer.template.code.startsWith('sith_warrior_')), 'no other class offers are shown')
  assert(swiftWeapon.template.stats.alacrity > 0, 'speed weapon has positive Alacrity')
  assert(swiftWeapon.template.weapon_damage < fieldWeapon.template.weapon_damage, 'speed weapon trades damage for Alacrity')
  const statLabels = { mastery: 'Мастерство', endurance: 'Выносливость', power: 'Мощь', force_tech_power: 'Сила / техномощь', accuracy: 'Точность', alacrity: 'Скорость', critical: 'Критический удар', defense: 'Уклонение', shield: 'Щит', absorption: 'Поглощение', armor_rating: 'Броня' }
  for (const offer of [fieldWeapon, swiftWeapon]) {
    assert.equal(offer.price_credits, '75')
    assert.equal(offer.template.required_level, 15)
    assert.equal(offer.template.slot, 'main_hand')
    const card = `[...document.querySelectorAll('.item-card')].find(card=>card.querySelector('h2')?.textContent===${JSON.stringify(offer.template.name)})`
    await wait(`(${card})?.querySelector('img')?.complete && (${card}).querySelector('img').naturalWidth>0`, 'level-fifteen weapon icon loaded')
    assert.equal(await evaluate(`(${card}).querySelector('img').getAttribute('src')`), '/' + offer.template.icon.replace(/^\//, ''), 'actual class weapon icon renders without fallback')
    assert.equal(await evaluate(`(${card}).querySelector('[data-weapon-damage] dd').textContent`), String(offer.template.weapon_damage))
    const expectedStats = Object.entries(offer.template.stats).filter(([, value]) => value !== 0).map(([key, value]) => [statLabels[key], String(value)])
    assert.deepEqual(await evaluate(`[...(${card}).querySelectorAll('dl > div:not([data-weapon-damage])')].map(row=>[row.querySelector('dt').textContent,row.querySelector('dd').textContent])`), expectedStats, 'all comparison stats match the API')
    assert.equal(await evaluate(`(${card}).querySelector('.item-page__price').textContent`), '75 кредитов')
    assert(await evaluate(`(${card}).textContent.includes('Требуемый уровень: 15')`))
  }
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
