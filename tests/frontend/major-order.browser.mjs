import assert from 'node:assert/strict'
import { launchChrome } from './helpers/chrome.mjs'

const [base, browser, profile, cookie, token, planetId, locationId, npcId, abilityId, allyToken, scenario] = process.argv.slice(2)
const chrome = await launchChrome(browser, profile)
try {
  const { sessionId: tab } = await chrome.newTab()
  const evaluate = expression => chrome.evaluate(tab, expression)
  const wait = (expression, label) => chrome.waitFor(tab, expression, label)
  const open = path => chrome.command('Page.navigate', { url: base + path }, tab)
  const card = "document.querySelector('[data-major-order]')"
  const request = (path, method = 'GET', body) => evaluate(`(async () => {
    const response = await fetch(${JSON.stringify(path)}, { method: ${JSON.stringify(method)}, headers: { 'Content-Type': 'application/json', 'X-Account-ID': '1' }, ${body ? `body: JSON.stringify(${JSON.stringify(body)}),` : ''} })
    return { status: response.status, body: await response.json() }
  })()`)
  await chrome.command('Network.setCookie', { name: cookie, value: token, url: base, httpOnly: true, sameSite: 'Lax' }, tab)
  await open('/galaxy')
  await wait(card, 'Empire faction major order')
  const navigation = await request('/api/world/navigation?character_id=1')
  assert.equal(navigation.status, 200)
  const order = navigation.body.major_order
  assert.equal(order.status, 'active')
  const goal = scenario === 'capture' ? 1 : 12
  assert.equal(order.required_victories, goal)
  assert.equal(order.victories, 0)
  assert.equal(navigation.body.destinations.find(item => String(item.planet_id) === planetId).reason, 'major_order')
  assert((await evaluate(card + '.textContent')).includes(order.title))
  assert((await evaluate(card + '.textContent')).includes(order.location_name))
  assert((await evaluate(card + '.textContent')).includes('любым NPC'))
  assert.equal(await evaluate(card + ".querySelector('progress').value"), 0)
  assert.equal(await evaluate(card + ".querySelector('progress').max"), goal)
  assert.equal(await evaluate(card + ".querySelector('time').dateTime"), order.ends_at)
  assert.equal(await evaluate(card + ".querySelector('time').textContent"),
    await evaluate(`new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(${JSON.stringify(order.ends_at)}))`))
  await chrome.command('Emulation.setDeviceMetricsOverride', { width: 320, height: 740, deviceScaleFactor: 1, mobile: true }, tab)
  assert.equal(await evaluate('document.documentElement.scrollWidth <= innerWidth'), true, 'narrow mobile has no horizontal overflow')
  assert.equal(await evaluate(card + ".querySelector('button').getBoundingClientRect().height >= 32"), true, 'usable travel control')
  await evaluate(card + ".querySelector('button').click()")
  await wait("document.querySelector('.world-position')?.dataset.planetCode === 'manaan'", 'order opens neutral Manaan')
  await wait(card + ".textContent.includes('Вы на целевой планете')", 'arrival removes duplicate flight action')
  assert.equal(await evaluate(card + ".querySelectorAll('button').length"), 0)
  if (scenario === 'expiry') {
    await wait(card + "?.dataset.orderStatus === 'expired'", 'visible order refreshes at the server deadline')
    assert((await evaluate(card + '.textContent')).includes('Срок истёк'))
    const row = "document.querySelector('.planet-list [data-planet-code=manaan]')"
    assert.equal(await evaluate(row + ".querySelector('button')"), null, 'expired neutral destination has no flight action')
    const home = "Array.from(document.querySelectorAll('button')).find(item => item.textContent === 'Вернуться в столицу')"
    await wait(home, 'expiry refresh offers return home')
    await evaluate(home + '.click()')
    await wait("document.querySelector('.world-position')?.dataset.planetCode === 'dromund_kaas'", 'expired order returns player home')
    assert.equal((await request('/api/world/navigation?character_id=1')).body.return_required, false)
  } else {
    const { sessionId: ally } = await chrome.newTab()
    await chrome.command('Network.setCookie', { name: cookie, value: allyToken, url: base, httpOnly: true, sameSite: 'Lax' }, ally)
    await chrome.command('Page.navigate', { url: `${base}/galaxy/planets/${planetId}/locations/${locationId}` }, ally)
    const attack = `document.querySelector('[data-attack-npc="${npcId}"]:not(:disabled)')`
    await chrome.waitFor(ally, attack, 'target area NPC for another Imperial account')
    await chrome.evaluate(ally, attack + '.click()')
    const ability = `document.querySelector('[data-ability-id="${abilityId}"][aria-disabled=false]')`
    await chrome.waitFor(ally, ability, 'ready combat ability')
    await chrome.evaluate(ally, ability + '.click()')
    await chrome.waitFor(ally, "document.querySelector('[data-battle-status=won]')", 'target NPC victory')
    await evaluate(`(() => {
      const input = document.querySelector('#planet-search')
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(input, 'Ма')
      input.dispatchEvent(new Event('input', { bubbles: true }))
      input.focus(); input.setSelectionRange(1, 2)
      window.majorOrderSearchInput = input
    })()`)
    await evaluate("window.dispatchEvent(new Event('focus'))")
    await wait(card + "?.querySelector('progress')?.value === 1", 'collective counter refreshes after another account victory')
    assert.deepEqual(await evaluate(`(() => {
      const input = document.querySelector('#planet-search')
      return { same: input === window.majorOrderSearchInput, focused: document.activeElement === input,
        value: input.value, selection: [input.selectionStart, input.selectionEnd] }
    })()`), { same: true, focused: true, value: 'Ма', selection: [1, 2] }, 'background refresh preserves the search DOM, focus, query and selection')
    await evaluate(`(() => {
      const input = document.querySelector('#planet-search')
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(input, '')
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })()`)
    if (scenario === 'active') {
      // Hold a real pre-flight navigation response while the player departs.
      // Releasing it afterward must not restore the old planet position.
      let held = null
      const off = chrome.on(event => {
        if (event.sessionId !== tab || event.method !== 'Fetch.requestPaused') return
        if (held === null) held = event.params.requestId
        else void chrome.command('Fetch.continueRequest', { requestId: event.params.requestId }, tab).catch(() => {})
      })
      try {
        await chrome.command('Fetch.enable', { patterns: [{ urlPattern: '*/api/world/navigation*', requestStage: 'Response' }] }, tab)
        const paused = chrome.nextEvent(tab, 'Fetch.requestPaused')
        await evaluate("window.dispatchEvent(new Event('focus'))")
        const stale = await paused
        await evaluate("document.querySelector('.planet-list [data-planet-code=dromund_kaas] button').click()")
        await wait("document.querySelector('.world-position')?.dataset.planetCode === 'dromund_kaas'", 'travel succeeds while background read is pending')
        await chrome.command('Fetch.continueRequest', { requestId: stale.requestId }, tab).catch(() => {})
      } finally {
        await chrome.command('Fetch.disable', {}, tab)
        off()
      }
      await evaluate('new Promise(resolve => setTimeout(resolve, 150))')
      assert.equal(await evaluate("document.querySelector('.world-position')?.dataset.planetCode"), 'dromund_kaas', 'stale pre-flight read cannot overwrite the arrival position')
      assert.equal((await request('/api/world/navigation?character_id=1')).body.position.planet.code, 'dromund_kaas')
    }
    if (scenario === 'capture') {
      await wait(card + "?.dataset.orderStatus === 'completed'", 'final real victory completes order')
      assert((await evaluate(card + '.textContent')).includes('Приказ выполнен'))
      assert.equal(await evaluate(card + ".querySelector('button')"), null, 'completed order has no temporary flight action')
      const captured = "document.querySelector('.planet-list [data-planet-code=manaan]')"
      assert.equal(await evaluate(captured + ".querySelector('.planet-control').textContent"), 'Империя', 'capture refresh updates planet ownership catalog')
      assert.equal((await request('/api/world/navigation?character_id=1')).body.return_required, false)
      await evaluate("document.querySelector('.planet-list [data-planet-code=dromund_kaas] button').click()")
      await wait("document.querySelector('.world-position')?.dataset.planetCode === 'dromund_kaas'", 'normal travel home after successful capture')
      const capturedNavigation = await request('/api/world/navigation?character_id=1')
      assert.equal(capturedNavigation.body.destinations.find(item => String(item.planet_id) === planetId).reason, 'available', 'permanent ownership replaces temporary order access')
      await evaluate(captured + ".querySelector('button').click()")
      await wait("document.querySelector('.world-position')?.dataset.planetCode === 'manaan'", 'captured planet remains reachable through normal catalog travel')
    }
    await open('/galaxy')
    await wait(card + "?.querySelector('progress')?.value === 1", 'server collective counter after re-entry')
    await chrome.command('Page.reload', {}, tab)
    await wait(card + "?.querySelector('progress')?.value === 1", 'persistent collective progress after reload')
    const beforeFailure = (await request('/api/world/navigation?character_id=1')).body.position
    await chrome.command('Network.setBlockedURLs', { urls: ['*/api/world/navigation*'] }, tab)
    await evaluate("window.dispatchEvent(new Event('focus'))")
    await wait("document.querySelector('[role=alert]')", 'navigation read failure is actionable')
    assert.equal(await evaluate("document.querySelector('.world-order, .planet-travel, .world-position')"), null, 'failed refresh exposes no stale movement controls')
    await chrome.command('Network.setBlockedURLs', { urls: [] }, tab)
    assert.deepEqual((await request('/api/world/navigation?character_id=1')).body.position, beforeFailure, 'failed read never moves the actor')
    await evaluate("Array.from(document.querySelectorAll('button')).find(item => item.textContent === 'Повторить').click()")
    await wait(card + "?.querySelector('progress')?.value === 1", 'retry restores authoritative world navigation')
    const switched = await request('/api/characters/active', 'PUT', { character_id: 2 })
    assert.equal(switched.status, 200)
    await open('/galaxy')
    await wait("document.querySelector('.world-position')?.dataset.planetCode === 'coruscant'", 'Republic navigation')
    assert.equal(await evaluate(`Boolean(${card})`), false, 'Empire order stays faction-specific')
    const republic = await request('/api/world/navigation?character_id=2')
    assert.equal(republic.body.major_order ?? null, null)
    assert.equal(republic.body.destinations.find(item => String(item.planet_id) === planetId).can_travel, false)
  }
  assert.deepEqual(chrome.exceptions, [])
} finally { await chrome.close() }
