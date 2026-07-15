# Site Archaeology — Bing Search

Findings from applying the archaeology protocol against Bing (English + Chinese UI) on 2026-07-15.

## Feature: `search <query>`

**URL:** `GET https://www.bing.com/search?q=<urlencode(query)>`

- No auth required.
- Results are SSR'd in the DOM — no XHR needed.
- Chinese UI (`zh-CN`) appends `&psq=<query>&u=<encrypted_url>` to the `<a href>`. English UI does not.

## DOM Structure

Each organic result lives in:

```html
<li class="b_algo" iid="SERP.NNNN">
  <style>...</style>
  <h2><a href="https://www.bing.com/ck/a?...">Title text</a></h2>
  <div><cite>https://example.com</cite></div>
  <p class="b_paractl">Snippet text...</p>
</li>
```

**Selectors:**

| Field   | Selector       | Notes |
|---------|----------------|-------|
| title   | `li.b_algo h2 a` innerText | |
| url     | `li.b_algo cite` innerText | Domain only (e.g. `https://claude.com`) |
| snippet | `li.b_algo p` innerText | May include " › " breadcrumb prefix; strip it |
| source  | same as `cite` | |

**Working evaluate call:**

```js
(() => {
  const items = document.querySelectorAll("li.b_algo");
  return JSON.stringify(Array.from(items).map(el => {
    const h2 = el.querySelector("h2 a");
    const cite = el.querySelector("cite");
    const p = el.querySelector("p");
    return {
      title: h2 ? h2.innerText.trim() : "",
      url: cite ? cite.innerText.trim() : "",
      snippet: p ? p.innerText.trim().replace(/\s+/g, " ").slice(0, 300) : "",
      source: cite ? cite.innerText.trim() : ""
    };
  }));
})()
```

## Gotchas

- **Encrypted href**: The `h2 a` `href` is a Bing redirect (`/ck/a?...&u=<encrypted>`). The real target URL is not directly decodable from the `u` parameter (Bing applies custom XOR/base64 obfuscation). However, each Bing redirect page embeds the real URL as a string literal in its HTML body. The CLI automatically follows each redirect (HTTP GET) and extracts the real URL from the response HTML.
- **Inline `<style>` in results**: Each `li.b_algo` contains an inline `<style>` block. `innerHTML` of the result item is noisy; extract by selector instead.
- **Snippet prefix**: Chinese UI snippets sometimes start with `› ` (breadcrumb). `.replace(/\s+/g, " ").slice(0, 300)` handles it.
- **Result count**: `document.querySelectorAll("li.b_algo")` typically returns 10–12 per page (includes "People also ask" boxes as `.b_algo` without `h2`).

## Known Failure Modes

- EU / anonymous browsers may hit a consent interstitial. Detect by checking `location.host.startsWith('consent.')` before extraction.
- Bing occasionally serves `li.b_ans` (answer boxes) interleaved with `li.b_algo`. The extractor skips those because they lack `h2 a`.
