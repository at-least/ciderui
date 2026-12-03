package signedin

// @invariant: byte for byte the text whose SHA-256 is stored in records' readerDigest (backticks spliced into Go raw string).
const reader = `async function reader(probes) {
  const canon = (x) => Array.isArray(x) ? ` + "`" + `[${x.map(canon).join(',')}]` + "`" + `
    : x && typeof x === 'object' ? ` + "`" + `{${Object.keys(x).sort().map((k) => ` + "`" + `${JSON.stringify(k)}:${canon(x[k])}` + "`" + `).join(',')}}` + "`" + `
    : JSON.stringify(x);
  const sha = async (s) => [...new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(s)))];
  const name = (e) => {
    const cls = [...e.classList].slice(0, 3).join(' ');
    const role = e.getAttribute('role');
    return ` + "`" + `${e.tagName.toLowerCase()}${cls ? ` + "`" + ` {${cls}}` + "`" + ` : ''}${role ? ` + "`" + `[role=${role}]` + "`" + ` : ''}` + "`" + `;
  };
  const find = (p) => {
    const root = p.shadow ? document.querySelector(p.shadow)?.shadowRoot : document;
    if (!root) return null;
    let all = [...root.querySelectorAll(p.select)].filter((e) => p.unseen || e.getClientRects().length);
    if (p.text !== undefined) all = all.filter((e) => e.textContent.trim() === p.text);
    let el = all[p.nth ?? 0] ?? null;
    for (let i = 0; el && i < (p.up ?? 0); i++) el = el.parentElement;
    return el;
  };
  const read = {};
  for (const p of probes) {
    const el = find(p);
    if (!el) { read[p.name] = null; continue; }
    const cs = getComputedStyle(el, p.pseudo ?? null);
    const styles = {};
    for (const k of p.props) styles[k] = cs.getPropertyValue(k);
    const r = el.getBoundingClientRect();
    read[p.name] = { html: name(el), styles, ...(p.box ? { box: { width: +r.width.toFixed(3), height: +r.height.toFixed(3) } } : {}) };
  }
  const result = {
    path: location.pathname.replace(/\d{6,}/g, '<app>').replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g, '<team>'),
    window: [innerWidth, innerHeight, devicePixelRatio],
    browser: navigator.userAgent.match(/Chrome\/[\d.]+/)[0],
    date: new Date().toISOString(),
    probes: read,
    probesDigest: await sha(canon(probes)),
    readerDigest: await sha(reader.toString()),
  };
  return { result, sha256: await sha(canon(result)) };
}`

// @invariant: byte for byte the text whose SHA-256 is stored in tokens records' readerDigest (backticks spliced into Go raw string).
const tokens = `async function tokens(spec, file) {
  const canon = (x) => Array.isArray(x) ? ` + "`" + `[${x.map(canon).join(',')}]` + "`" + `
    : x && typeof x === 'object' ? ` + "`" + `{${Object.keys(x).sort().map((k) => ` + "`" + `${JSON.stringify(k)}:${canon(x[k])}` + "`" + `).join(',')}}` + "`" + `
    : JSON.stringify(x);
  const sha = async (s) => [...new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(s)))];
  const names = new Set();
  const walk = (rules) => {
    for (const r of rules) {
      if (r.cssRules) walk(r.cssRules);
      if (r.selectorText === ':root') for (const p of r.style) if (p.startsWith('--tb-')) names.add(p);
    }
  };
  for (const s of document.styleSheets) walk(s.cssRules);
  const excludes = spec.exclude.map((e) => new RegExp(e));
  const root = getComputedStyle(document.documentElement);
  const read = {};
  for (const n of [...names].sort()) {
    if (!spec.prefixes.some((p) => n.startsWith(p)) || excludes.some((e) => e.test(n))) continue;
    read[n] = root.getPropertyValue(n).trim();
  }
  const result = {
    path: location.pathname.replace(/\d{6,}/g, '<app>').replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g, '<team>'),
    window: [innerWidth, innerHeight, devicePixelRatio],
    browser: navigator.userAgent.match(/Chrome\/[\d.]+/)[0],
    date: new Date().toISOString(),
    tokens: read,
    probesDigest: await sha(canon(spec)),
    readerDigest: await sha(tokens.toString()),
  };
  const text = JSON.stringify({ ...result, sha256: await sha(canon(result)) }, null, 1) + '\n';
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([text], { type: 'application/json' }));
  a.download = file;
  document.body.append(a);
  a.click();
  a.remove();
  return { count: Object.keys(read).length, bytes: text.length };
}`
