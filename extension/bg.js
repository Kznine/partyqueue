// รับคำสั่งจากคลิกขวา ปุ่มลัด และปุ่ม + บนรูปคลิป (add.js) แล้วส่งเข้าคิว
const HOME = 'http://localhost:8080';
const WATCH = ['https://www.youtube.com/watch*', 'https://www.youtube.com/shorts/*', 'https://music.youtube.com/watch*', 'https://youtu.be/*'];
const LISTS = ['https://www.youtube.com/playlist*', 'https://music.youtube.com/playlist*'];
chrome.sidePanel.setPanelBehavior({ openPanelOnActionClick: true }).catch(() => {});
chrome.runtime.onInstalled.addListener(() => chrome.contextMenus.removeAll(() => {
  const add = (id, title, contexts, extra) => chrome.contextMenus.create({ id, title, contexts, ...extra });
  add('add', 'เพิ่มเข้าคิว', ['link'], { targetUrlPatterns: WATCH }); add('next', 'เล่นเป็นเพลงถัดไป', ['link'], { targetUrlPatterns: WATCH }); add('list', 'ใส่ทั้งเพลย์ลิสต์ลงคิว', ['link'], { targetUrlPatterns: LISTS });
  add('padd', 'เพิ่มคลิปนี้เข้าคิว', ['page', 'video'], { documentUrlPatterns: WATCH }); add('pnext', 'เล่นคลิปนี้เป็นเพลงถัดไป', ['page', 'video'], { documentUrlPatterns: WATCH }); add('plist', 'ใส่ทั้งเพลย์ลิสต์ลงคิว', ['page'], { documentUrlPatterns: LISTS });
}));
const idOf = (url) => { try { const u = new URL(url); const v = u.hostname === 'youtu.be' ? u.pathname.slice(1, 12) : u.searchParams.get('v') || (u.pathname.match(/^\/(?:shorts|live)\/([\w-]{11})/) || [])[1] || ''; return /^[\w-]{11}$/.test(v) ? v : ''; } catch { return ''; } };
let clear;
function badge(text, color, title) { chrome.action.setBadgeText({ text }); chrome.action.setBadgeBackgroundColor({ color }); chrome.action.setTitle({ title }); clearTimeout(clear); clear = setTimeout(() => { chrome.action.setBadgeText({ text: '' }); chrome.action.setTitle({ title: 'เปิดแถบคิวเพลง' }); }, 3500); }
async function post(path, body) {
  try {
    const r = await fetch(HOME + path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }), j = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(j.error || 'ทำไม่สำเร็จ'); badge('✓', '#1E9E5A', 'เรียบร้อย'); return { ok: true };
  } catch (e) { const error = e.message === 'Failed to fetch' ? 'เปิดโปรแกรม PartyQueue ก่อน' : e.message; badge('!', '#D92565', error); return { ok: false, error }; }
}
const send = async (path, body) => (await post(path, body)).ok;

// บอกโปรแกรมว่าใช้รุ่นไหน ถ้าโปรแกรมวางไฟล์ใหม่กว่าไว้แล้ว โหลดตัวเองใหม่หนึ่งครั้ง แล้วเปิดหน้าต่างรวมกลับมา
const newer = (a, b) => { const x = a.split('.').map(Number), y = b.split('.').map(Number); for (let i = 0; i < 4; i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) > (y[i] || 0); return false; };
async function hello() {
  const ver = chrome.runtime.getManifest().version;
  try {
    const r = await fetch(HOME + '/api/ext/hello', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ver }) }); if (!r.ok) return;
    const to = (await r.json()).ver; if (!to || !newer(to, ver)) return;
    const s = await chrome.storage.local.get('tried'); if (s.tried === to) return;
    await chrome.storage.local.set({ tried: to }); chrome.runtime.reload(); // หน้าต่างแอปเห็นว่าส่วนขยายเดิมหายไป แล้วรีเฟรชตัวเอง (add.js)
  } catch {} // โปรแกรมยังไม่เปิด
}
chrome.storage.local.get('again').then(async (s) => { if (!s.again?.length) return; await chrome.storage.local.remove('again'); for (const t of s.again) chrome.tabs.reload(t).catch(() => {}); });
// อัปเดตจากส่วนขยายรุ่น 1.2 ถึง 1.4 ซึ่งหน้าต่างรีเฟรชตัวเองไม่เป็น
chrome.runtime.onInstalled.addListener(async () => { try { for (const w of await chrome.windows.getAll({ populate: true, windowTypes: ['app', 'popup'] })) for (const t of w.tabs || []) if (/^https:\/\/www\.youtube\.com\//.test(t.url || '')) chrome.tabs.reload(t.id).catch(() => {}); } catch {} });
hello();
chrome.runtime.onMessage.addListener((m, from, reply) => {
  if (from.id === chrome.runtime.id && m?.kq === 'hello') { hello(); return; }
  if (from.id !== chrome.runtime.id || m?.kq !== 'add' || !/^[\w-]{11}$/.test(m.vid)) return;
  post('/api/add', { vid: m.vid, next: false }).then(reply); return true; // ตอบทีหลัง
});
const addClip = (url, next) => { const vid = idOf(url); return vid ? send('/api/add', { vid, next }) : badge('!', '#D92565', 'หน้านี้ไม่ใช่คลิป YouTube'); };
chrome.contextMenus.onClicked.addListener((i) => {
  const page = i.menuItemId.startsWith('p'), what = page ? i.menuItemId.slice(1) : i.menuItemId, url = page ? i.pageUrl : i.linkUrl;
  if (what === 'list') { badge('…', '#8F2BD9', 'กำลังดึงเพลย์ลิสต์'); send('/api/settings/set', { do: 'queueList', value: url }); } else addClip(url, what === 'next');
});
chrome.commands.onCommand.addListener(async (c, tab) => { if (c === 'add') addClip(tab?.url || '', false); if (c === 'play') send('/api/ctl', { do: 'toggle' }); if (c === 'next') send('/api/ctl', { do: 'next' }); });
