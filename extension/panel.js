// แถบข้าง: แสดงหน้าควบคุมของโปรแกรม และบอกโปรแกรมว่าตอนนี้เปิดคลิปไหนอยู่
const HOME = 'http://localhost:8080', YT = 'https://www.youtube.com';
const VER = chrome.runtime?.getManifest?.().version || '0'; // ว่างได้ถ้าส่วนขยายกำลังโหลดตัวเองใหม่พอดี
const DOCK = new URLSearchParams(location.search).get('dock') === '1'; // อยู่ในหน้าต่างเดียวกับ YouTube
let frame = null, last = '';
const idOf = (url) => { try { const u = new URL(url); if (!/(^|\.)youtube\.com$/.test(u.hostname)) return ''; const v = u.searchParams.get('v') || (u.pathname.match(/^\/(?:shorts|live)\/([\w-]{11})/) || [])[1] || ''; return /^[\w-]{11}$/.test(v) ? v : ''; } catch { return ''; } };
async function tell(force) {
  if (!chrome.tabs) return; // ส่วนขยายกำลังโหลดใหม่
  const [t] = await chrome.tabs.query({ active: true, lastFocusedWindow: true });
  const url = t?.url || '', vid = idOf(url), title = vid ? (t.title || '').replace(/^\(\d+\)\s*/, '').replace(/ - YouTube( Music)?$/, '') : '';
  let list = ''; try { list = new URL(url).searchParams.get('list') || ''; } catch {}
  const m = { kq: 'clip', vid, title, list: vid || /\/playlist/.test(url) ? list : '' }, k = JSON.stringify(m);
  if (frame && (force || k !== last)) { last = k; frame.contentWindow.postMessage(m, HOME); }
}
async function check() {
  let up = false; try { up = (await fetch(HOME + '/healthz', { signal: AbortSignal.timeout(2500) })).ok; } catch {}
  document.getElementById('off').hidden = up;
  if (up && !frame) { frame = document.createElement('iframe'); frame.allow = 'autoplay; fullscreen; microphone; encrypted-media; clipboard-write; local-network-access; loopback-network'; frame.src = HOME + '/control?panel=1' + (DOCK ? '&dock=1&v=' + VER : ''); frame.onload = () => tell(true); document.body.append(frame); }
  if (!up && frame) { frame.remove(); frame = null; }
  if (!up && DOCK) parent.postMessage({ kq: 'off' }, YT);
}
addEventListener('message', (e) => { if (e.origin !== HOME) return; if (e.data?.kq === 'ready') tell(true); if (DOCK && ['hole', 'quiet'].includes(e.data?.kq)) parent.postMessage(e.data, YT); });
if (DOCK) addEventListener('message', (e) => { if (e.origin === YT && e.source === parent && e.data?.kq === 'ytplay') frame?.contentWindow.postMessage({ kq: 'ytplay' }, HOME); });
if (chrome.tabs) { chrome.tabs.onActivated.addListener(() => tell()); chrome.tabs.onUpdated.addListener((i, c) => { if (c.url || c.title || c.status === 'complete') tell(); }); chrome.windows.onFocusChanged.addListener(() => tell()); }
check(); setInterval(check, 3000);
