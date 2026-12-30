// ปุ่ม + บนรูปคลิปใน YouTube คลิกเดียวเข้าคิว ไม่วางบนตัวเล่นหลัก และอ่านเฉพาะรหัสคลิปจากลิงก์ของรูป
const LINK = 'a[href*="/watch?"],a[href*="/shorts/"]', PLAYER = '#movie_player,ytd-player,.html5-video-player';
const idOf = (url) => { try { const u = new URL(url, location.href), v = u.searchParams.get('v') || (u.pathname.match(/^\/shorts\/([\w-]{11})/) || [])[1] || ''; return /^[\w-]{11}$/.test(v) ? v : ''; } catch { return ''; } };
const state = new Map(); // รหัสคลิป -> wait, ok, no
const FACE = { wait: '…', ok: '✓', no: '!' };
function make(cls) { const b = document.createElement('span'); b.className = 'kqadd' + cls; b.setAttribute('role', 'button'); return b; }
function paint(b, vid) {
  const s = state.get(vid) || '', t = FACE[s] || '+'; if (b.textContent !== t) b.textContent = t;
  if (b.dataset.v !== vid) b.dataset.v = vid; if ((b.dataset.s || '') !== s) b.dataset.s = s;
  if (!b.title) { b.title = 'เพิ่มเข้าคิวเพลงปาร์ตี้'; b.setAttribute('aria-label', b.title); }
}
const mine = (a) => [...a.children].find((e) => e.classList.contains('kqadd'));

// YouTube โหลดคลิปเพิ่มตอนเลื่อน และนำกล่องเดิมไปใส่คลิปใหม่ จึงไล่ดูซ้ำทุกครั้งที่หน้าเปลี่ยน
function scan() {
  for (const a of document.querySelectorAll(LINK)) {
    const vid = idOf(a.href); let b = mine(a);
    if (!vid || a.closest(PLAYER) || !a.querySelector('img,yt-image,yt-thumbnail-view-model')) { b?.remove(); continue; }
    const r = a.getBoundingClientRect(); if (r.width && r.height < 50) { b?.remove(); continue; } // ลิงก์ในข้อความที่มีรูปไอคอนเล็ก ไม่ใช่รูปคลิป
    if (!b) { if (!r.width) continue; if (getComputedStyle(a).position === 'static') a.style.position = 'relative'; b = make(''); b.tabIndex = 0; a.append(b); }
    paint(b, vid);
  }
}
let due = 0; const later = () => { due ||= setTimeout(() => { due = 0; scan(); follow(); }, 250); };
new MutationObserver((l) => { if (l.some((m) => !(m.target.closest?.('.kqadd,#kqsay')) && ![...m.addedNodes].some((n) => n.classList?.contains('kqadd')))) later(); }).observe(document.documentElement, { childList: true, subtree: true, attributes: true, attributeFilter: ['href', 'hidden'] });

for (const n of ['load', 'yt-navigate-finish', 'resize', 'scrollend']) addEventListener(n, later, { capture: true, passive: true }); // รูปเพิ่งขึ้นหรือหน้าเพิ่งโผล่ ขนาดจึงเพิ่งรู้

// ชี้ค้างไว้ YouTube จะเล่นตัวอย่างทับรูป ปุ่มลอยนี้อยู่ตำแหน่งเดียวกัน จึงยังกดได้
const hot = make(' kqhot'); hot.hidden = true; document.body.append(hot);
let cur = null, x = -1, y = -1;
function follow() {
  if (!hot.isConnected) document.body.append(hot);
  const r = cur?.isConnected && mine(cur) && cur.getBoundingClientRect(), vid = r && idOf(cur.href);
  hot.hidden = !(vid && x >= r.left && x <= r.right && y >= r.top && y <= r.bottom && r.top > 50) || !!document.fullscreenElement;
  if (hot.hidden) return; paint(hot, vid); hot.style.left = r.left + 8 + 'px'; hot.style.top = r.top + 8 + 'px';
}
addEventListener('pointermove', (e) => { x = e.clientX; y = e.clientY; const a = e.target.closest?.(LINK); if (a && mine(a)) cur = a; follow(); }, { capture: true, passive: true });
addEventListener('scroll', follow, { capture: true, passive: true });
document.documentElement.addEventListener('mouseleave', () => { x = y = -1; follow(); });

let say = null, sayT = 0;
function tell(text) {
  if (!say) { say = document.createElement('div'); say.id = 'kqsay'; say.setAttribute('role', 'status'); }
  if (!say.isConnected) document.body.append(say); say.textContent = text; say.hidden = false; clearTimeout(sayT); sayT = setTimeout(() => { say.hidden = true; }, 3500);
}
function set(vid, s) { s ? state.set(vid, s) : state.delete(vid); for (const b of document.querySelectorAll('.kqadd')) if (b.dataset.v === vid) paint(b, vid); }
async function add(vid) {
  if (state.get(vid) === 'wait') return; set(vid, 'wait'); let r;
  try { r = await chrome.runtime.sendMessage({ kq: 'add', vid }); } catch { r = { error: 'ส่วนขยายเพิ่งอัปเดต รีเฟรชหน้า YouTube หนึ่งครั้ง' }; }
  const ok = !!r?.ok; set(vid, ok ? 'ok' : 'no'); tell(ok ? 'เพิ่มเข้าคิวแล้ว' : r?.error || 'เพิ่มไม่สำเร็จ ลองอีกครั้ง'); setTimeout(() => set(vid, ''), 3500);
}
// ดักก่อน YouTube เห็น คลิกที่ + จึงไม่เปิดคลิป และรับเฉพาะการกดของคนจริง
for (const n of ['pointerdown', 'pointerup', 'mousedown', 'mouseup', 'click', 'dblclick', 'auxclick', 'touchstart', 'touchend', 'dragstart', 'keydown']) addEventListener(n, (e) => {
  const b = e.target.closest?.('.kqadd'); if (!b) return;
  if (n === 'keydown' && e.key !== 'Enter' && e.key !== ' ') return;
  e.stopImmediatePropagation(); if (!n.startsWith('touch') && !n.startsWith('pointer')) e.preventDefault();
  if (e.isTrusted && (n === 'keydown' || n === 'click' && e.button === 0)) { const vid = b === hot ? b.dataset.v : idOf(b.parentElement?.href); if (vid) add(vid); }
}, { capture: true, passive: false });
scan();

// ---- หน้าต่างแอป: หน้าของโปรแกรมคลุมทั้งหน้าต่าง หน้าค้นหาเจาะช่องให้เห็นและกด YouTube ได้ตามปกติ
// ใช้เฉพาะหน้าต่างที่โปรแกรมเปิดให้ หน้า YouTube ปกติไม่เปลี่ยน
const KEY = 'kq-dock', root = document.documentElement; let dock = false;
try {
  if ([location.href, performance.getEntriesByType('navigation')[0]?.name || ''].some((u) => new URL(u).searchParams.get('kq') === '1')) sessionStorage.setItem(KEY, 'on');
  dock = !!sessionStorage.getItem(KEY);
} catch {}
if (dock) {
  const f = document.createElement('iframe'); f.id = 'kqdock'; f.title = 'คิวเพลงปาร์ตี้'; f.allow = 'autoplay; fullscreen; microphone; encrypted-media; clipboard-write; local-network-access; loopback-network'; f.src = chrome.runtime.getURL('panel.html?dock=1');
  const from = new URL(f.src).origin, video = () => document.querySelector('#movie_player video'); let hole = null, t = 0, off = false, met = false;
  const lay = () => {
    const full = !!document.fullscreenElement && document.fullscreenElement !== f; root.classList.toggle('kqdock', !full); root.classList.toggle('kqoff', off); if (!hole && !off) video()?.pause();
    const s = off && !full ? { l: 0, r: 380, b: 0, t: 0 } : hole && !full ? { l: hole.l, r: innerWidth - hole.r, b: innerHeight - hole.b, t: hole.t } : null; root.classList.toggle('kqhole', !!s); if (s) for (const k in s) root.style.setProperty('--kq' + k, Math.round(s[k]) + 'px'); dispatchEvent(new Event('resize')); later();
  };
  const cut = (m) => { met = true; if (off && m.kq === 'off') return; off = m.kq === 'off';
    const ok = ['l', 't', 'r', 'b', 'w', 'h'].every((k) => Number.isFinite(m[k])) && m.r - m.l > 50 && m.b - m.t > 50; hole = ok ? m : null;
    f.style.clipPath = ok ? `path(evenodd,"M0 0H${m.w}V${m.h}H0ZM${m.l} ${m.t}H${m.r}V${m.b}H${m.l}Z")` : ''; clearTimeout(t); t = setTimeout(lay, 160);
  };
  addEventListener('message', (e) => { if (e.origin !== from || e.source !== f.contentWindow) return; if (['hole', 'off'].includes(e.data?.kq)) cut(e.data); if (e.data?.kq === 'quiet') video()?.pause(); });
  document.addEventListener('play', (e) => { if (e.target.closest?.('#movie_player')) { if (!hole && !off) e.target.pause(); else f.contentWindow.postMessage({ kq: 'ytplay' }, from); } }, true);
  document.addEventListener('fullscreenchange', lay); f.addEventListener('pointerenter', () => { x = y = -1; follow(); });
  root.append(f); lay(); setInterval(() => { if (!chrome.runtime?.id) location.reload(); }, 1000); // ส่วนขยายเพิ่งโหลดตัวเองใหม่
  setTimeout(() => { if (!met) cut({ kq: 'off' }); }, 8000); // โปรแกรมไม่ตอบ ก็ยังใช้ YouTube ได้ มีแค่แถบบอกอยู่ขวา
}
try { chrome.runtime.sendMessage({ kq: 'hello', dock }).catch(() => {}); } catch {}
