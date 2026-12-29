// แถบข้าง: แสดงหน้าควบคุมของโปรแกรม และบอกโปรแกรมว่าตอนนี้เปิดคลิปไหนอยู่
const HOME = 'http://localhost:8080';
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
  if (up && !frame) { frame = document.createElement('iframe'); frame.allow = 'clipboard-write; local-network-access; loopback-network'; frame.src = HOME + '/control?panel=1' + (DOCK ? '&dock=1' : ''); frame.onload = () => tell(true); document.body.append(frame); }
  if (!up && frame) { frame.remove(); frame = null; }
}
addEventListener('message', (e) => { if (e.origin !== HOME) return; if (e.data?.kq === 'ready') tell(true); if (DOCK && e.data?.kq === 'hide') parent.postMessage({ kq: 'hide' }, 'https://www.youtube.com'); });
if (chrome.tabs) { chrome.tabs.onActivated.addListener(() => tell()); chrome.tabs.onUpdated.addListener((i, c) => { if (c.url || c.title || c.status === 'complete') tell(); }); chrome.windows.onFocusChanged.addListener(() => tell()); }
check(); setInterval(check, 3000);
