async function reader(probes) {
  const canon = (x) => Array.isArray(x) ? `[${x.map(canon).join(',')}]`
    : x && typeof x === 'object' ? `{${Object.keys(x).sort().map((k) => `${JSON.stringify(k)}:${canon(x[k])}`).join(',')}}`
    : JSON.stringify(x);
  const sha = async (s) => [...new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(s)))];
  const name = (e) => {
    const cls = [...e.classList].slice(0, 3).join(' ');
    const role = e.getAttribute('role');
    return `${e.tagName.toLowerCase()}${cls ? ` {${cls}}` : ''}${role ? `[role=${role}]` : ''}`;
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
    browser: await (async () => {
      const ua = await navigator.userAgentData.getHighEntropyValues(['fullVersionList']);
      const chrome = ua.fullVersionList.find((b) => b.brand === 'Google Chrome');
      return `chrome ${chrome.version} on ${{ macOS: 'darwin', Linux: 'linux', Windows: 'win32' }[ua.platform] ?? ua.platform}`;
    })(),
    date: new Date().toISOString(),
    probes: read,
    probesDigest: await sha(canon(probes)),
    readerDigest: await sha(reader.toString()),
  };
  return { result, sha256: await sha(canon(result)) };
}
