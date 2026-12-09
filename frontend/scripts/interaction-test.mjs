#!/usr/bin/env node
import { spawn } from 'node:child_process'
import { createRequire } from 'node:module'
import { setTimeout as delay } from 'node:timers/promises'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'
import assert from 'node:assert/strict'

const require = createRequire(import.meta.url)
const puppeteer = await import(pathToFileURL(require.resolve(join('..', '..', 'scripts', 'puppeteer', 'node_modules', 'puppeteer-core'))).href)
const frontendDir = join(import.meta.dirname, '..')
const viteCLI = join(frontendDir, 'node_modules', 'vite', 'bin', 'vite.js')
const port = 4174
const origin = `http://127.0.0.1:${port}`
const url = `${origin}/gowkhtmltopdf/#/showcase`

const server = spawn(process.execPath, [viteCLI, 'preview', '--host', '127.0.0.1', '--port', String(port)], {
  cwd: frontendDir,
  stdio: ['ignore', 'pipe', 'pipe'],
})

async function waitForServer() {
  for (let attempt = 0; attempt < 50; attempt += 1) {
    try {
      const response = await fetch(`${origin}/gowkhtmltopdf/`)
      if (response.ok) return
    } catch {
      // Vite is still starting.
    }
    await delay(100)
  }
  throw new Error('frontend preview server did not start')
}

try {
  await waitForServer()
  const browser = await puppeteer.launch({
    executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage', '--disable-gpu'],
  })

  try {
    const page = await browser.newPage()
    await page.setViewport({ width: 1280, height: 900 })
    await page.goto(url, { waitUntil: 'networkidle0' })
    await page.waitForSelector('.showcase-card')
    assert.equal(await page.$('.cardbox'), null, 'showcase should not open a cardbox before a user click')

    await page.click('.showcase-card')
    await page.waitForSelector('.cardbox')
    assert.equal(await page.$eval('.cardbox-page', (element) => getComputedStyle(element).overflow), 'auto', 'image preview should own its scroll region')

    await page.click('button[aria-label="Zoom In"]')
    assert.equal(await page.$eval('.zoom-indicator', (element) => element.textContent), '150%', 'image zoom button should increase the zoom')
    const zoomedImage = await page.$eval('.cardbox-page img', (element) => ({
      width: element.getBoundingClientRect().width,
      containerWidth: element.parentElement.clientWidth,
      scrollWidth: element.parentElement.scrollWidth,
      clientWidth: element.parentElement.clientWidth,
    }))
    assert.ok(zoomedImage.width > zoomedImage.containerWidth, `zoomed image should be wider than its viewport: ${JSON.stringify(zoomedImage)}`)
    assert.ok(zoomedImage.scrollWidth > zoomedImage.clientWidth, `zoomed image should make the viewport scrollable: ${JSON.stringify(zoomedImage)}`)

    await page.keyboard.down('Control')
    await page.keyboard.press('=')
    await page.keyboard.up('Control')
    assert.equal(await page.$eval('.zoom-indicator', (element) => element.textContent), '200%', 'Control plus should zoom the image in')
    await page.keyboard.down('Control')
    await page.keyboard.press('-')
    await page.keyboard.up('Control')
    assert.equal(await page.$eval('.zoom-indicator', (element) => element.textContent), '150%', 'Control minus should zoom the image out')

    const bounds = await page.$eval('.cardbox-page', (element) => {
      const rect = element.getBoundingClientRect()
      return { left: rect.left, top: rect.top, width: rect.width, height: rect.height }
    })
    const scrollBefore = await page.$eval('.cardbox-page', (element) => ({ top: element.scrollTop, left: element.scrollLeft }))
    await page.mouse.move(bounds.left + bounds.width / 2, bounds.top + bounds.height / 2)
    await page.mouse.wheel({ deltaY: 260 })
    await delay(100)
    const scrollAfter = await page.$eval('.cardbox-page', (element) => ({ top: element.scrollTop, left: element.scrollLeft }))
    assert.ok(scrollAfter.top > scrollBefore.top || scrollAfter.left > scrollBefore.left, `image preview should respond to wheel scrolling: ${JSON.stringify({ scrollBefore, scrollAfter })}`)

    console.log('Showcase interaction smoke passed for click-only opening, image zoom, Control shortcuts, and scrolling.')

    // Keep these checks on the built site: Router upgrades must preserve
    // hash URLs on GitHub Pages as well as client-side navigation.
    async function waitForRoute(path, selector) {
      await page.waitForFunction((expected) => window.location.hash === `#${expected}`, {}, path)
      await page.waitForSelector(selector)
      if (path.startsWith('/documentation/')) {
        await page.waitForFunction((expected) => {
          const activeLink = document.querySelector('.docs-link.active')
          const breadcrumb = document.querySelector('.docs-breadcrumbs strong')
          return activeLink?.getAttribute('href') === `#${expected}`
            && activeLink.textContent.trim() === breadcrumb?.textContent.trim()
        }, {}, path)
      }
    }

    async function openRoute(path, expectedPath, selector) {
      await page.goto(`${origin}/gowkhtmltopdf/#${path}`, { waitUntil: 'networkidle0' })
      await waitForRoute(expectedPath, selector)
    }

    await openRoute('/', '/', '.landing-actions')
    await page.click('.site-nav-desktop a[href="#/documentation"]')
    await waitForRoute('/documentation/getting-started', '.docs-breadcrumbs')
    assert.equal(await page.$eval('.docs-breadcrumbs strong', (element) => element.textContent), 'Getting Started')

    await page.click('a.docs-link[href="#/documentation/cli"]')
    await waitForRoute('/documentation/cli', '.docs-breadcrumbs')
    assert.equal(await page.$eval('.docs-breadcrumbs strong', (element) => element.textContent), 'CLI')

    await page.goBack()
    await waitForRoute('/documentation/getting-started', '.docs-breadcrumbs')
    await page.goForward()
    await waitForRoute('/documentation/cli', '.docs-breadcrumbs')
    await page.reload({ waitUntil: 'networkidle0' })
    await waitForRoute('/documentation/cli', '.docs-breadcrumbs')
    assert.equal(await page.$eval('.docs-breadcrumbs strong', (element) => element.textContent), 'CLI')

    await page.click('.site-nav-desktop .nav-search-trigger')
    await page.waitForSelector('.palette-input')
    await page.type('.palette-input', 'Architecture & Pipeline')
    await page.waitForFunction(() => document.querySelector('.palette-item-selected .palette-item-title')?.textContent === 'Architecture & Pipeline')
    await page.keyboard.press('Enter')
    await waitForRoute('/documentation/architecture', '.docs-breadcrumbs')
    await page.waitForSelector('.palette-dialog', { hidden: true })

    await openRoute('/getting-started', '/documentation/getting-started', '.docs-breadcrumbs')
    await openRoute('/documentation', '/documentation/getting-started', '.docs-breadcrumbs')
    await openRoute('/missing-navigation-test-page', '/missing-navigation-test-page', '.not-found-page')
    assert.equal(await page.$eval('.not-found-page h1', (element) => element.textContent), '404 - Page not found')
    await page.click('.not-found-page a[href="#/"]')
    await waitForRoute('/', '.landing-actions')

    console.log('Navigation smoke passed for menus, direct links, reload, history, command search, legacy redirects, and 404 recovery.')
  } finally {
    await browser.close()
  }
} finally {
  server.kill('SIGTERM')
}
