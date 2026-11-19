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
  const detail = () => evaluate(`fetch('/api/battles/detail?battle_id=${battleId}&character_id=2',{headers:{'X-Account-ID':'1'}}).then(r=>{if(!r.ok)throw Error('battle '+r.status);return r.json()})`)
  const layouts = async label => {
    for (const width of [320, 480]) {
      await chrome.command('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: false }, tab)
      assert(await evaluate('document.documentElement.scrollWidth<=document.documentElement.clientWidth'), `${label} overflow ${width}`)
      if (process.env.CHARACTER_SCREENSHOT_DIR) {
        await mkdir(process.env.CHARACTER_SCREENSHOT_DIR, { recursive: true })
        const { data } = await chrome.command('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true }, tab)
        await writeFile(path.join(process.env.CHARACTER_SCREENSHOT_DIR, `loot-${label}-${width}.png`), Buffer.from(data, 'base64'))
      }
    }
  }
  await chrome.command('Network.setCookie', { name: cookieName, value: token, url: baseURL, httpOnly: true, sameSite: 'Lax' }, tab)
  await chrome.command('Page.navigate', { url: baseURL + '/battle/' + battleId }, tab)
  await wait(`document.querySelector('[data-battle-status=active]') && document.querySelector('.ability-bar button[aria-disabled=false]')`, 'active battle ready')
  assert.equal(await evaluate(`document.querySelectorAll('[aria-labelledby=loot-heading]').length`), 0)
  const active = await detail()
  assert.equal(active.battle.status, 'active')
  assert(!JSON.stringify(active).includes('loot'), 'active JSON must not disclose planned loot')
  assert(!JSON.stringify(active).includes('roll_seed'), 'seed must remain private')
  await evaluate(`document.querySelector('.ability-bar button[aria-disabled=false]').click()`)
  await wait(`document.querySelector('[data-battle-status=won] [aria-labelledby=loot-heading] .item-card')`, 'victory loot card')
  const won = await detail()
  const reward = won.events.find(event => event.kind === 'won')?.loot
  assert(reward, 'won event contains awarded item')
  assert.equal(reward.template.required_level, 10)
  assert.equal(won.events.filter(event => event.loot).length, 1)
  const id = JSON.stringify(reward.item_id), name = JSON.stringify(reward.template.name)
  assert.equal(await evaluate(`document.querySelector('[aria-labelledby=loot-heading]').dataset.itemId`), reward.item_id)
  assert.equal(await evaluate(`document.querySelector('[aria-labelledby=loot-heading] .item-card h2').textContent`), reward.template.name)
  await wait(`document.querySelector('[aria-labelledby=loot-heading] img')?.complete && document.querySelector('[aria-labelledby=loot-heading] img').naturalWidth>0`, 'loot image loaded')
  await wait(`document.body.innerText.includes('Добыча: '+${name})`, 'journal item name')
  await layouts('battle')
  await chrome.command('Page.reload', {}, tab)
  await wait(`document.querySelector('[aria-labelledby=loot-heading]')?.dataset.itemId===${id}`, 'same loot after reload')
  assert.deepEqual((await detail()).events.find(event => event.kind === 'won').loot, reward)
  assert.equal(await evaluate(`document.querySelectorAll('[aria-labelledby=loot-heading]').length`), 1)
  await evaluate(`document.querySelector('[aria-labelledby=loot-heading] a[href="/inventory"]').click()`)
  await wait(`document.querySelector('.item-list [data-item-id]')?.dataset.itemId===${id}`, 'awarded item in inventory')
  assert.equal(await evaluate(`document.querySelectorAll('.item-list [data-item-id]').length`), 1)
  assert.equal(await evaluate(`document.querySelectorAll('.item-list > li').length`), 1)
  assert.equal(await evaluate(`document.querySelector('.item-list .item-card h2').textContent`), reward.template.name)
  assert(await evaluate(`document.querySelector('.item-list').innerText.includes('Требуется уровень 10')`), 'level-one player keeps level-ten loot with equip requirement')
  await layouts('inventory')
  assert.deepEqual(chrome.exceptions, [])
  console.log('PASS loot: hidden active choice, real victory card and journal, loaded image, stable reward after reload, exact inventory item, level requirement, narrow layouts')
} finally { await chrome.close() }
