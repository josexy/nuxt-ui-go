// Keep the mount point at its final size until Go draws the first frame.
;(() => {
  const { runtime, wasm } = document.currentScript.dataset
  // Some browsers bypass their HTTP cache for files this large. Reuse
  // only the exact content-hashed binary, never a different release.
  let cache
  let candidate
  async function binary() {
    try {
      cache = await caches.open('nuxt-ui-go:wasm:' + new URL('.', new URL(wasm, location.href)).pathname)
      const hit = await cache.match(wasm)
      if (hit) return hit
    } catch {
      cache = null
    }
    const response = await fetch(wasm, { signal: controller.signal })
    if (cache && response.ok && !response.headers.get('Cache-Control')?.includes('no-store')) {
      candidate = response.clone()
    }
    return response
  }

  async function remember(response) {
    try {
      const previous = await cache.keys()
      await cache.put(wasm, response)
      for (const key of previous) {
        if (key.url !== new URL(wasm, location.href).href) await cache.delete(key)
      }
    } catch {
      // Quota or storage restrictions do not prevent using this page.
    }
  }

  const root = document.documentElement
  const get = id => document.getElementById(id)
  const host = get('mygo')
  const status = get('startup')
  const controller = new AbortController()
  const timeout = setTimeout(() => fail(new Error('Startup timeout')), 45000)

  function fail(error) {
    if (root.dataset.site === 'error') return
    const started = root.dataset.site === 'ready'
    clearTimeout(timeout)
    controller.abort()
    candidate = null
    if (cache && !started) cache.delete(wasm).catch(() => {})
    host.inert = true
    host.setAttribute('aria-hidden', 'true')
    get('current').hidden = true
    if (started) get('problem').textContent = status.dataset.stopped
    get('retry').href = location.href
    root.dataset.site = 'error'
    console.error(error)
  }

  document.addEventListener('site-ready', () => {
    if (controller.signal.aborted) return
    clearTimeout(timeout)
    host.removeAttribute('aria-hidden')
    get('current').setAttribute('aria-current', 'page')
    get('current').hidden = false
    root.dataset.site = 'ready'
    if (candidate) {
      void remember(candidate)
      candidate = null
    }
  }, { once: true })

  document.addEventListener('site-mode', ({ detail: mode }) => {
    if (mode === 'system') delete root.dataset.mygoTheme
    else if (root.dataset.mygoTheme !== mode) root.dataset.mygoTheme = mode
    try { localStorage.setItem('nuxt-color-mode', mode) } catch {}
  })

  async function launch() {
    // The Go web backend also asks for localStorage to read its locale.
    // An exception from the JS property getter escapes syscall/js.Get.
    // On storage-denied origins supply a page-local, non-persisting store.
    try { void window.localStorage } catch {
      Object.defineProperty(window, 'localStorage', {
        configurable: true,
        value: { getItem: () => null, setItem() {}, removeItem() {} }
      })
    }
    const go = new Go()
    const response = await binary()
    if (!response.ok) throw new Error('WASM HTTP ' + response.status)
    const stream = WebAssembly.instantiateStreaming &&
      response.headers.get('Content-Type')?.split(';')[0] === 'application/wasm'
    const result = stream
      ? await WebAssembly.instantiateStreaming(response, go.importObject)
      : await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject)
    if (controller.signal.aborted) return
    await go.run(result.instance)
    fail(new Error('Website stopped'))
  }
  const script = document.createElement('script')
  script.src = runtime
  script.onerror = () => fail(new Error('Go runtime unavailable'))
  script.onload = () => launch().catch(fail)
  document.head.append(script)
})()
