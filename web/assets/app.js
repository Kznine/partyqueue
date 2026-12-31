// ส่วนที่ทั้งสามหน้าใช้ร่วมกัน
export const $ = (s, r = document) => r.querySelector(s);
export const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

// สร้าง element โดยข้อความทุกอย่างเป็น text เสมอ ชื่อคลิปจึงแทรกโค้ดไม่ได้
export function h(tag, props = {}, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null || v === false) continue;
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'class') e.className = v;
    else if (k === 'style') e.style.cssText = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  e.append(...kids.flat().filter((x) => x !== null && x !== undefined && x !== false));
  return e;
}

const PATH = {
  search: 'M10 4 a6 6 0 1 0 .01 0 M14.5 14.5 L20 20', queue: 'M4 6 H20 M4 12 H20 M4 18 H13',
  mic: 'M12 3 a3 3 0 0 1 3 3 v5 a3 3 0 0 1 -6 0 v-5 a3 3 0 0 1 3 -3 M6 11 a6 6 0 0 0 12 0 M12 17 v4',
  x: 'M6 6 L18 18 M18 6 L6 18', grip: 'M5 7 H19 M5 12 H19 M5 17 H19', sun: 'M12 7.5 a4.5 4.5 0 1 0 .01 0 M12 1.5 v2 M12 20.5 v2 M1.5 12 h2 M20.5 12 h2 M4.6 4.6 L6 6 M18 18 l1.4 1.4 M19.4 4.6 L18 6 M6 18 l-1.4 1.4',
  gear: 'M4 7 H11 M17 7 H20 M14 4 a3 3 0 1 0 .01 0 M4 17 H7 M13 17 H20 M10 14 a3 3 0 1 0 .01 0', full: 'M4 9 V4 H9 M15 4 H20 V9 M20 15 V20 H15 M9 20 H4 V15',
  loop: 'M5 11 V10 a4 4 0 0 1 4 -4 H19 M16 3 L19 6 L16 9 M19 13 V14 a4 4 0 0 1 -4 4 H5 M8 15 L5 18 L8 21',
  stack: 'M4 9 H20 V20 H4Z M7 5.5 H17 M9.5 2.5 H14.5', sing: 'M4 5 H20 M4 10 H12 M4 15 H9 M14.5 16.8 a2.3 2.3 0 1 0 .01 0 M16.8 19 V9.5 Q17.5 12 20.5 12.5', clock: 'M12 3 a9 9 0 1 0 .01 0 M12 7.5 V12 L15 14', text: 'M4 6 H20 M4 11 H16 M4 16 H19 M4 21 H12', people: 'M9 4.5 a3.5 3.5 0 1 0 .01 0 M2.5 20 a6.5 6.5 0 0 1 13 0 M16 5 a3.2 3.2 0 0 1 0 6.2 M18 14.2 a6 6 0 0 1 3.5 5.8',
  shuffle: 'M3 7 H7 L16 17 H20 M17 14 L20 17 L17 20 M3 17 H7 L10 13.7 M13 10.3 L16 7 H20 M17 4 L20 7 L17 10', vol: 'M4 9.5 V14.5 H8 L13 19 V5 L8 9.5Z M16.5 9 a4.5 4.5 0 0 1 0 6 M19 6.5 a8 8 0 0 1 0 11', spark: 'M12 3 V7 M12 17 V21 M3 12 H7 M17 12 H21 M6 6 L8.5 8.5 M15.5 15.5 L18 18 M18 6 L15.5 8.5 M8.5 15.5 L6 18',
  home: 'M4 11 L12 4 L20 11 V20 H14.5 V14 H9.5 V20 H4Z', heart: 'M12 20 C5 15 3 11.5 3 8.5 A4.5 4.5 0 0 1 12 7 A4.5 4.5 0 0 1 21 8.5 C21 11.5 19 15 12 20Z', tv: 'M3 5 H21 V17 H3Z M8 21 H16', wide: 'M9 6 L3 12 L9 18 M15 6 L21 12 L15 18',
  wheel: 'M12 3 a9 9 0 1 0 .01 0 M12 3 V21 M3 12 H21 M5.7 5.7 L18.3 18.3 M18.3 5.7 L5.7 18.3',
  plus: 'M12 5 V19 M5 12 H19', knob: 'M12 3 a9 9 0 1 0 .01 0 M12 7 V12'
};
const FILL = { play: 'M7 4 L20 12 L7 20Z', pause: 'M6 4 h4.5 v16 h-4.5Z M13.5 4 h4.5 v16 h-4.5Z', next: 'M4 4 L14 12 L4 20Z M16 4 h4 v16 h-4Z', back: 'M20 4 L10 12 L20 20Z M4 4 h4 v16 h-4Z', liked: 'M12 20 C5 15 3 11.5 3 8.5 A4.5 4.5 0 0 1 12 7 A4.5 4.5 0 0 1 21 8.5 C21 11.5 19 15 12 20Z', moon: 'M20.5 14.5 A9 9 0 1 1 10.5 3.5 A7 7 0 0 0 20.5 14.5Z' };
export function icon(n, size = 24) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS(s.namespaceURI, 'path');
  for (const [k, v] of Object.entries({ viewBox: '0 0 24 24', width: size, height: size, 'aria-hidden': 'true' })) s.setAttribute(k, v);
  p.setAttribute('d', FILL[n] || PATH[n]);
  if (FILL[n]) p.setAttribute('fill', 'currentColor');
  else for (const [k, v] of Object.entries({ fill: 'none', stroke: 'currentColor', 'stroke-width': 2.3, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' })) p.setAttribute(k, v);
  s.append(p); return s;
}

export async function api(path, body) {
  let r;
  try {
    r = await fetch(path, body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  } catch { throw new Error('ต่อเครื่องหลักไม่ได้ ตรวจอินเทอร์เน็ต หรือสแกนคิวอาร์บนจออีกครั้ง'); }
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw Object.assign(new Error(j.error || 'ทำไม่สำเร็จ ลองอีกครั้ง'), { status: r.status });
  return j;
}
export function toast(t, ms = 3000) {
  let b = $('#toasts'); if (!b) document.body.append(b = h('div', { id: 'toasts', role: 'status' }));
  const e = h('div', {}, t); b.append(e); while (b.children.length > 3) b.firstChild.remove();
  setTimeout(() => { e.style.opacity = 0; setTimeout(() => e.remove(), 400); }, ms);
}
export const act = (p) => p.catch((e) => { toast(e.message, 4500); });

// ข้อมูลสดจากเครื่องหลัก
export const live = { st: null, tick: { key: '', pos: 0, live: false }, at: 0 };
// ---- ธีมปีใหม่: สีทองแดง พลุ ไฟประดับ และนับถอยหลัง เปิดเองช่วง 20 ธ.ค. ถึง 5 ม.ค. เว้นแต่ตั้งไว้เอง
export const now = () => Date.now() + (['localhost', '127.0.0.1'].includes(location.hostname) ? live.st?.eve?.clock || 0 : 0); // มือถือตั้งเวลาเองอยู่แล้ว แก้เฉพาะคอมเครื่องหลัก
export const season = (d = new Date(now())) => d.getMonth() === 11 && d.getDate() >= 20 || d.getMonth() === 0 && d.getDate() <= 5;
export const festOn = () => !live.plain && (live.st?.fest === 'on' || live.st?.fest !== 'off' && !!live.st && season());
let festT = 0, sky = null; const boxes = new Set();
export function festive() {
  const on = festOn(); if (on) document.documentElement.dataset.fest = 'ny'; else delete document.documentElement.dataset.fest;
  if (on && !festT) festT = setInterval(count, 250); if (!on && festT) { clearInterval(festT); festT = 0; } count(); if (on) sky ||= fireworks(); else { sky?.stop(); sky = null; }
}
// กล่องนับถอยหลัง วางได้หลายที่ พอถึงเที่ยงคืนเปลี่ยนเป็นคำอวยพร
export function nye(big) { const b = h('div', { class: 'nye panel' + (big ? ' big' : ''), hidden: true, role: 'timer', 'aria-live': 'off' }, h('p'), h('b', { class: 'd' })); boxes.add(b); count(); return b; }
function count() {
  const n = new Date(now()), on = festOn() && season(n), greet = n.getMonth() === 0, y = n.getFullYear() + (greet ? 543 : 544), s = Math.ceil((new Date(n.getFullYear() + 1, 0, 1) - n) / 1000), two = (v) => String(v).padStart(2, '0');
  const fresh = greet && n.getDate() === 1 && n.getHours() === 0 && n.getMinutes() < 2; sky?.party(on && fresh);
  for (const b of boxes) {
    b.hidden = !on; if (!on) continue; const [p, t] = b.children, d = Math.floor(s / 86400), ten = !greet && s <= 10; b.classList.toggle('ten', ten); b.classList.toggle('now', fresh);
    const a = greet ? 'สวัสดีปีใหม่' : ten ? 'พร้อมกัน' : 'นับถอยหลังสู่ปี ' + y, v = greet ? String(y) : ten ? String(s) : (d ? d + ' วัน ' : '') + [Math.floor(s / 3600) % 24, Math.floor(s / 60) % 60, s % 60].map(two).join(':');
    if (p.textContent !== a) p.textContent = a; if (t.textContent !== v) { t.textContent = v; if (ten && !still()) t.animate([{ transform: 'scale(1.5)', opacity: .3 }, { transform: 'none', opacity: 1 }], { duration: 500, easing: 'cubic-bezier(.16,1,.3,1)' }); }
  }
}
// พลุอยู่หลังเนื้อหาเสมอ ไม่ทับวิดีโอ
function fireworks() {
  const bg = document.querySelector('.bg'); if (!bg) return null; const c = h('canvas', { class: 'sky' }); bg.append(c); const g = c.getContext('2d'), C = ['#FFD166', '#FF5D73', '#FFF1C9', '#5CD6C8', '#FF9F45'];
  let W, H, z, id = 0, last = 0, next = 0, many = false, P = [], R = []; const dust = Array.from({ length: 46 }, () => ({ x: Math.random(), y: Math.random(), r: .6 + Math.random() * 2, s: Math.random() * 6, v: .004 + Math.random() * .01 }));
  const size = () => { z = live.lights ? Math.min(1, 1600 / innerWidth) : Math.min(devicePixelRatio || 1, 1.5); W = innerWidth; H = innerHeight; c.width = W * z; c.height = H * z; g.lineCap = 'round'; if (still()) draw(performance.now()); };
  const pop = (x, y) => { const col = C[Math.floor(Math.random() * C.length)], n = 80 + Math.random() * 40, k = Math.min(W, 1500) * (.17 + Math.random() * .1); for (let i = 0; i < n; i++) { const a = i / n * 6.283, v = k * (.12 + .88 * Math.sqrt(Math.random())); P.push({ x, y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, l: 1, col: Math.random() < .2 ? '#FFF1C9' : col }); } };
  function lights(t) {
    if (!live.lights) return; const n = Math.max(8, Math.round(W / 74)), y = (x) => 3 + 13 * Math.abs(Math.sin(x / W * Math.PI * Math.round(n / 5))); g.globalAlpha = .55; g.strokeStyle = '#8A6A3A'; g.lineWidth = 1.5; g.beginPath(); for (let x = 0; x <= W; x += 8) g.lineTo(x, y(x)); g.stroke();
    for (let i = 0; i < n; i++) { const x = (i + .5) * W / n, on = .45 + .55 * Math.abs(Math.sin(t / 900 + i * 1.7)); g.fillStyle = C[i % C.length]; g.globalAlpha = on * .28; g.beginPath(); g.arc(x, y(x) + 7, 12, 0, 7); g.fill(); g.globalAlpha = on; g.beginPath(); g.arc(x, y(x) + 7, 4.5, 0, 7); g.fill(); }
  }
  function draw(t) {
    const dt = Math.min(.12, (t - last) / 1000); last = t; g.setTransform(z, 0, 0, z, 0, 0); g.clearRect(0, 0, W, H);
    for (const d of dust) { d.y -= d.v * dt * 3; if (d.y < 0) { d.y = 1; d.x = Math.random(); } g.globalAlpha = .25 + .5 * Math.abs(Math.sin(t / 1300 + d.s)); g.fillStyle = '#FFD166'; g.beginPath(); g.arc(d.x * W, d.y * H, d.r, 0, 7); g.fill(); }
    if (!still()) {
      if (t > next && P.length < 1500) { R.push({ x: W * (.08 + Math.random() * .84), y: H, to: H * (.15 + Math.random() * .6) }); next = t + (many ? 260 : 3800 + Math.random() * 3500); }
      R = R.filter((r) => { r.y -= H * .75 * dt; g.globalAlpha = .8; g.fillStyle = '#FFF1C9'; g.fillRect(r.x - 1, r.y, 2, 14); if (r.y < r.to) { pop(r.x, r.y); return false; } return true; });
      P = P.filter((p) => { p.l -= dt * .62; p.vx *= 1 - dt * 1.3; p.vy = p.vy * (1 - dt * 1.3) + 46 * dt; p.x += p.vx * dt; p.y += p.vy * dt; if (p.l <= 0) return false; g.globalAlpha = Math.min(1, p.l * 1.5); g.strokeStyle = p.col; g.lineWidth = 1.2 + p.l * 1.8; g.beginPath(); g.moveTo(p.x - p.vx * .07, p.y - p.vy * .07); g.lineTo(p.x, p.y); g.stroke(); return true; });
    }
    lights(t);
  }
  const loop = (t) => { id = requestAnimationFrame(loop); if (t - last > (live.lite ? 1e9 : live.lights ? 46 : 30) && !live.cover) draw(t); if (!live.lite) delete c.dataset.s; else if (!live.cover && c.dataset.s !== W + 'x' + H) { c.dataset.s = W + 'x' + H; P = []; R = []; draw(t); } }; size(); addEventListener('resize', size); if (!still()) id = requestAnimationFrame(loop);
  return { party(v) { if (v && !many) next = 0; many = v; }, stop() { cancelAnimationFrame(id); removeEventListener('resize', size); c.remove(); } };
}
export function connect(on) {
  let ver = ''; const taps = new Set();
  const got = (n, d) => {
    if (n === 'state') { if (ver && ver !== d.ver) { on.update?.(); location.reload(); return; } ver = d.ver; live.st = d; festive(); on.state?.(d); }
    else if (n === 'tick') { live.tick = d; live.at = performance.now(); on.tick?.(d); } else on[n]?.(d);
    for (const f of taps) try { f(n, d); } catch { taps.delete(f); }
  };
  // ช่องดูจอทีวีรับข้อมูลต่อจากหน้าควบคุม ไม่เปิดสายใหม่ เพราะ Chrome จำกัดจำนวนสายต่อเครื่อง
  if (live.watch) { const p = parent.kqFeed; p.taps.add(got); addEventListener('pagehide', () => p.taps.delete(got)); if (p.live.st) { got('state', p.live.st); got('tick', { ...p.live.tick, pos: p.position() }); } return; }
  window.kqFeed = { taps, live, position };
  const ask = async () => { // ลิงก์สาธารณะส่งแบบต่อเนื่องไม่ได้ จึงถามเป็นรอบ เครื่องหลักตอบทันทีที่มีอะไรเปลี่ยน
    for (let since = 0; ;) {
      try { const r = await fetch('/api/poll?since=' + since, { cache: 'no-store' }); if (!r.ok) throw 0; const j = await r.json(); since = j.seq; on.online?.(true); for (const x of j.events) got(x.e, x.d); }
      catch { on.online?.(false); since = 0; await new Promise((r) => setTimeout(r, 1500)); }
    }
  };
  if (location.hostname.endsWith('.trycloudflare.com')) { ask(); return; }
  const es = new EventSource('/events'); let any = false, wait;
  for (const n of ['state', 'tick', 'toast', 'say', 'seek']) es.addEventListener(n, (e) => { any = true; got(n, JSON.parse(e.data)); });
  wait = setTimeout(() => { if (!any) { es.close(); ask(); } }, 6000);
  es.onopen = () => on.online?.(true); es.onerror = () => on.online?.(false);
}
export function position() {
  const { st, tick, at } = live;
  if (!st?.now || tick.key !== st.now.key) return 0;
  return tick.pos + (st.playing && tick.live ? Math.min(9, (performance.now() - at) / 1000) : 0);
}

export const clock = (s) => { s = Math.max(0, Math.floor(s || 0)); const m = Math.floor(s / 60), p = (n) => String(n).padStart(2, '0'); return m >= 60 ? Math.floor(m / 60) + ':' + p(m % 60) + ':' + p(s % 60) : m + ':' + p(s % 60); };
export const views = (n) => !n ? '' : n >= 1e6 ? 'ดู ' + (n / 1e6).toFixed(n < 1e7 ? 1 : 0) + ' ล้านครั้ง' : 'ดู ' + n.toLocaleString('th-TH') + ' ครั้ง';
export const cover = (v) => '/cover/' + v;
export const pic = (s) => h('img', { src: cover(s.vid), alt: '', loading: 'lazy', draggable: 'false' });
const TINT = ['#FF7A6B', '#19B5D8', '#B58CFF', '#FFB02E', '#FF9EC2', '#8BE0A4', '#7CC4FF', '#FFC24B'];
export function face(name, id, size) {
  if (id === 'auto' || id === 'nye') { const e = h('span', { class: 'face', 'aria-hidden': 'true', style: 'background:var(--grad);color:#fff' + (size ? `;width:${size}px;height:${size}px` : '') }, icon(id === 'nye' ? 'spark' : 'loop', (size || 24) * .66)); return e; }
  let n = 0; for (const c of id || '') n = (n * 31 + c.charCodeAt(0)) >>> 0;
  const t = name.replace(/^(พี่|ลุง|ป้า|น้า|น้อง)(?=.)/, '').replace(/^[เแโใไ](?=.)/, '');
  return h('span', { class: 'face', 'aria-hidden': 'true', style: `background:${TINT[n % TINT.length]}` + (size ? `;width:${size}px;height:${size}px;font-size:${size / 2 + 1}px` : '') }, [...t][0] || '');
}

export function setMode(m) { document.documentElement.dataset.mode = m; }
export function modeButton(get, set) {
  const b = h('button', { class: 'ic', style: 'width:50px;height:50px;border-radius:25px;background:var(--row)' });
  b.draw = () => { const d = get() === 'dark'; b.setAttribute('aria-label', d ? 'เปลี่ยนเป็นโหมดสว่าง' : 'เปลี่ยนเป็นโหมดมืด'); b.replaceChildren(icon(d ? 'moon' : 'sun')); };
  b.onclick = () => { set(get() === 'dark' ? 'light' : 'dark'); b.draw(); if (!still()) b.firstChild.animate([{ transform: 'rotate(-120deg) scale(.4)' }, { transform: 'none' }], { duration: 600, easing: 'cubic-bezier(.3,1.3,.4,1)' }); };
  b.draw(); return b;
}
export function ownMode() {
  let m = 'dark'; try { m = localStorage.getItem('kq-mode') || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark'); } catch {}
  setMode(m);
  return modeButton(() => m, (v) => { m = v; setMode(v); try { localStorage.setItem('kq-mode', v); } catch {} });
}
export function backdrop() { const b = h('div', { class: 'bg', 'aria-hidden': 'true' }, h('div', {}, h('i'), h('i'), h('i'))); document.body.prepend(b); return b; }

// หา 3 สีเด่นจากภาพปก แล้วค่อย ๆ เปลี่ยนแสงพื้นหลัง
export async function tint(bg, vid) {
  const spots = bg.querySelectorAll('i'); if (bg.dataset.v === vid) return; bg.dataset.v = vid || '';
  let c = ['#FF7A6B', '#C22BA8', '#6A45F0'];
  if (vid) try {
    const im = new Image(); im.src = cover(vid); await im.decode();
    const cv = document.createElement('canvas'); cv.width = 32; cv.height = 18;
    const g = cv.getContext('2d', { willReadFrequently: true }); g.drawImage(im, 0, 0, 32, 18);
    const d = g.getImageData(0, 0, 32, 18).data, bin = Array.from({ length: 12 }, () => ({ w: 0, x: 0, y: 0, l: 0 }));
    for (let i = 0; i < d.length; i += 4) {
      const r = d[i] / 255, gr = d[i + 1] / 255, b = d[i + 2] / 255, mx = Math.max(r, gr, b), mn = Math.min(r, gr, b), k = mx - mn; if (k < .12) continue;
      const hue = (mx === r ? ((gr - b) / k + 6) % 6 : mx === gr ? (b - r) / k + 2 : (r - gr) / k + 4) * 60, t = bin[Math.floor(hue / 30) % 12];
      t.w += k; t.x += Math.cos(hue * Math.PI / 180) * k; t.y += Math.sin(hue * Math.PI / 180) * k; t.l += (mx + mn) / 2 * k;
    }
    const top = bin.filter((b) => b.w > 1.5).sort((a, b) => b.w - a.w).slice(0, 3).map((b) => [(Math.atan2(b.y, b.x) * 180 / Math.PI + 360) % 360, b.l / b.w]);
    if (top.length) c = [0, 1, 2].map((i) => { const [u, l] = top[i] || [top[0][0] + i * 28, top[0][1]]; return `hsl(${Math.round(u)} 78% ${Math.round(Math.max(44, Math.min(66, l * 100)))}%)`; });
  } catch {}
  if (bg.dataset.v !== (vid || '')) return;
  spots.forEach((e, i) => { e.style.backgroundColor = c[i]; }); bg.dispatchEvent(new CustomEvent('tint', { detail: c }));
}

// คิวที่ลากสลับได้ ใช้ได้ทั้งนิ้ว เมาส์ และคีย์บอร์ด
export function queueList(root, { extra, canMove, me, scroller, move }) {
  const els = new Map(); let g = null, wait = null, first = true;
  const row = (s) => {
    const e = h('li', { class: 'q' }); e.key = s.key;
    e.title2 = h('b', { class: 'cut' }); e.who = h('div', { class: 'who' }); e.more = h('span', { style: 'display:flex;align-items:center;flex:none' });
    e.grip = h('button', { class: 'grip', onpointerdown: (v) => grab(e, v), onkeydown: (v) => { const d = v.key === 'ArrowUp' ? -1 : v.key === 'ArrowDown' ? 1 : 0; if (d) { v.preventDefault(); nudge(e, d); } } }, icon('grip', 22));
    e.append(pic(s), h('div', { class: 'm' }, e.title2, e.who), e.more, e.grip); return e;
  };
  const boxes = () => new Map([...root.children].map((e) => [e, e.offsetTop]));
  const settle = (old) => { if (!still()) for (const e of root.children) { const d = old.get(e) - e.offsetTop; if (e !== g?.e && d) e.animate([{ transform: `translateY(${d}px)` }, { transform: 'none' }], { duration: 560, easing: 'cubic-bezier(.16,1,.3,1)' }); } };
  function nudge(e, d) {
    const l = [...root.children], i = l.indexOf(e), j = i + d; if (j < 0 || j >= l.length) return;
    act(move(e.key, (d < 0 ? l[j] : l[j + 1])?.key || '')); setTimeout(() => e.grip.focus(), 250);
  }
  function grab(e, v) {
    if (v.button) return; v.preventDefault(); const from = e.nextSibling;
    g = { e, y: v.clientY, off: v.clientY - e.getBoundingClientRect().top }; e.classList.add('drag');
    const place = () => {
      const top = g.y - g.off - root.getBoundingClientRect().top, mid = (x) => x.offsetTop + x.offsetHeight / 2;
      for (let i = 0; i < 50; i++) { // ขยับเพื่อนบ้านแทนการย้ายแถวที่ถืออยู่ นิ้วจึงไม่หลุด
        const p = e.previousElementSibling, n = e.nextElementSibling, o = boxes();
        if (p && top < mid(p)) root.insertBefore(p, e.nextSibling); else if (n && top + e.offsetHeight > mid(n)) root.insertBefore(n, e); else break;
        settle(o);
      }
      e.style.transform = `translateY(${top - e.offsetTop}px) scale(1.02)`;
    };
    const mv = (x) => { if (x.pointerId !== v.pointerId) return; g.y = x.clientY; place(); };
    const roll = setInterval(() => { const b = scroller?.(); if (!b) return; const r = b.getBoundingClientRect(), k = g.y < r.top + 60 ? -9 : g.y > Math.min(r.bottom, innerHeight) - 130 ? 9 : 0; if (k) { b.scrollTop += k; place(); } }, 16);
    const up = (x) => {
      if (x.pointerId !== v.pointerId) return; clearInterval(roll); removeEventListener('pointermove', mv); removeEventListener('pointerup', up); removeEventListener('pointercancel', up);
      const t = e.style.transform; e.style.transform = ''; g = null;
      if (!still()) { const a = e.animate([{ transform: t }, { transform: 'none' }], { duration: 380, easing: 'cubic-bezier(.16,1,.3,1)' }); a.onfinish = () => e.classList.remove('drag'); } else e.classList.remove('drag');
      const w = wait; wait = null;
      if (e.nextSibling !== from) move(e.key, e.nextSibling?.key || '').catch((err) => { toast(err.message, 4500); render(live.st.queue); }); else if (w) render(w);
    };
    addEventListener('pointermove', mv); addEventListener('pointerup', up); addEventListener('pointercancel', up);
  }
  function render(list) {
    if (g) { wait = list; return; }
    const old = boxes(), keep = new Set(list.map((s) => s.key));
    for (const [k, e] of els) if (!keep.has(k)) { e.remove(); els.delete(k); }
    list.forEach((s, i) => {
      let e = els.get(s.key); const fresh = !e; if (fresh) els.set(s.key, e = row(s));
      if (root.children[i] !== e) root.insertBefore(e, root.children[i] || null);
      e.title2.textContent = s.title; const mine = me && s.byId === me();
      e.classList.toggle('mine', !!mine); e.who.replaceChildren(face(s.by, s.byId), h('span', { class: 'cut' }, s.byId === 'auto' ? s.why : (mine ? 'คุณ' : s.by) + (s.from ? ' ร้องค้างไว้' : ' เพิ่ม')));
      e.more.replaceChildren(...(extra?.(s, mine) || [])); const ok = canMove(); e.grip.hidden = !ok; e.grip.setAttribute('aria-label', 'ลากเพื่อสลับคิว ' + s.title + ' หรือกดลูกศรขึ้นลง');
      if (fresh && !first && !still()) e.animate([{ transform: 'translateX(60px)', opacity: 0 }, { transform: 'none', opacity: 1 }], { duration: 800, easing: 'cubic-bezier(.16,1,.3,1)' });
    });
    settle(new Map([...old].filter(([e]) => e.isConnected))); first = false;
  }
  return { render };
}

// เนื้อร้อง: เปลี่ยนบรรทัดตามเวลาในไฟล์เนื้อเท่านั้น ไม่เดาว่าร้องจบเมื่อไร
export function lyricClock(lines) {
  const L = [];
  for (const l of lines) {
    if (!l.text) continue; const last = L[L.length - 1];
    if (last && l.t - last.t < .25) { if (!/[ก-๙]/.test(last.text) && /[ก-๙]/.test(l.text)) last.text = l.text; } else L.push({ t: l.t, text: l.text.replace(/\s+/g, ' '), k: l.k }); // เวลาเดียวกันคือคำแปล เก็บไว้บรรทัดเดียว
  }
  return { lines: L, est: lines.est };
}
// เวลาจาก YouTube มาเป็นช่วง ๆ และแกว่งได้ จึงเดินนาฬิกาเอง ไม่ยอมถอยหลังเว้นแต่กดเลื่อนเพลง
export function smoothClock() {
  let p = 0, last = 0, raw = -1, rawAt = 0;
  return (target, moving) => {
    const n = performance.now(), dt = Math.min(.25, (n - last) / 1000); last = n;
    if (target !== raw) { raw = target; rawAt = n; } const goal = raw + (moving ? Math.min(1.2, (n - rawAt) / 1000) : 0), e = goal - p;
    if (Math.abs(e) > 1.5) p = goal; else if (moving) p += dt * Math.max(.6, Math.min(1.4, 1 + e * .8)); return p;
  };
}
// ทุกบรรทัดเคลื่อนด้วยสปริงที่จำความเร็วเดิมไว้ เปลี่ยนท่อนถี่แค่ไหนก็ไหลต่อกัน ไม่เริ่มใหม่
export function lyricRoll(box, at = .5, tap = null) {
  const roll = h('div', { class: 'roll' }); box.classList.add('lyr'); box.replaceChildren(roll);
  let L = [], rows = [], cur = -1, y = 0, v = 0, last = 0, key = null, high = 0, snap = true, soft = false;
  const measure = () => {
    high = box.clientHeight; const room = roll.clientWidth * .97; rows.forEach((r) => { r.e.style.fontSize = ''; });
    const wide = rows.map((r) => r.s.offsetWidth); rows.forEach((r, k) => { if (wide[k] > room) r.e.style.fontSize = (room / wide[k]).toFixed(3) + 'em'; }); // ท่อนยาวย่อให้อยู่บรรทัดเดียว
    rows.forEach((r) => { r.mid = r.e.offsetTop + r.e.offsetHeight / 2; }); snap = true;
  };
  new ResizeObserver(measure).observe(box); document.fonts?.ready.then(measure);
  const paint = (r) => { r.s.style.opacity = ((r.near ? .82 : .3) * (1 - r.k) + r.k).toFixed(3); r.g.style.opacity = r.k.toFixed(3); r.e.style.transform = `scale(${((soft ? .92 : .8) * (1 - r.k) + r.k).toFixed(4)})`; };
  return {
    set(c) {
      const k = JSON.stringify(c?.lines || []) + !!c?.est; if (k === key) return; soft = !!c?.est; box.classList.toggle('est', soft && !!tap); box.classList.toggle('soft', soft); key = k; L = c?.lines || []; cur = -1; // เนื้อเดิมไม่ต้องวาดใหม่
      rows = L.map((l) => { const g = h('i', { 'aria-hidden': 'true', 'data-t': l.text }), s = h('span', {}, l.text); return { e: h('p', { class: 'd', onclick: soft && tap && (() => tap(l)) }, g, s), s, g, k: 0, w: 0, mid: 0 }; }); roll.replaceChildren(...rows.map((r) => r.e)); rows.forEach(paint); measure();
    },
    draw(p) {
      const n = performance.now(), dt = Math.min(.05, (n - last) / 1000); last = n; if (!L.length || !high) return;
      let i = -1; while (i + 1 < L.length && L[i + 1].t - .3 <= p) i++; i = Math.max(0, i);
      if (i < cur && L[cur].t - p < 1.5) i = cur; // แกว่งนิดเดียวตรงรอยต่อ ไม่ต้องเด้งกลับ
      if (cur < 0 || Math.abs(i - cur) > 6) snap = true;
      if (i !== cur) { rows[cur]?.e.removeAttribute('aria-current'); rows[i].e.setAttribute('aria-current', 'true'); cur = i; if (soft) rows.forEach((r, k) => { const n = Math.abs(k - i) <= 2; if (n !== !!r.near) { r.near = n; paint(r); } }); } // เวลาโดยประมาณ ให้เห็นท่อนรอบ ๆ ชัดด้วย
      const goal = high * at - rows[i].mid, hard = snap || still(); snap = false;
      const W = 5.2, m = 3; // สปริงหน่วงพอดี ไม่เด้งเกิน คำนวณย่อย 3 ครั้งต่อเฟรม
      if (hard) { y = goal; v = 0; } else for (let q = 0; q < m; q++) { const d = dt / m; v += (W * W * (goal - y) - 2 * W * v) * d; y += v * d; }
      roll.style.transform = `translate3d(0,${y.toFixed(2)}px,0)`;
      rows.forEach((r, k) => { const t = k === i ? 1 : 0; if (hard) { r.k = t; r.w = 0; } else if (Math.abs(r.k - t) < .002 && Math.abs(r.w) < .01) { if (r.k === t) return; r.k = t; r.w = 0; } else for (let q = 0; q < m; q++) { const d = dt / m; r.w += (W * W * (t - r.k) - 2 * W * r.w) * d; r.k += r.w * d; } paint(r); });
    }
  };
}
// บอกใต้คิวอาร์ตามจริงว่ามือถือเข้าได้ไหม และต้องทำอะไร คืน [ข้อความสั้น, ข้อความยาว, เข้าไม่ได้]
export function doorWay(st) {
  if (st.pub === 'on') return st.pubErr ? ['ลองสแกนก่อน', st.pubErr, false] : ['ใช้เน็ตไหนก็ได้', 'เน็ตมือถือหรือ Wi-Fi ก็ได้', false];
  const shut = st.vpn === 'only' ? ['ปิด VPN ที่คอมก่อน', 'ปิด VPN ที่คอมก่อน แล้วสแกนใหม่'] : st.door ? ['ไฟร์วอลล์กั้นอยู่', 'ไฟร์วอลล์ของ Windows กั้นมือถืออยู่'] : null;
  if (st.public && st.pub !== 'error') return ['กำลังเปิดลิงก์', (st.pubErr || 'กำลังเปิดลิงก์ให้เข้าจากเน็ตไหนก็ได้') + ' คิวอาร์จะเปลี่ยนเอง' + (shut ? '' : ' ระหว่างนี้ใช้ Wi-Fi เดียวกันได้'), !!shut];
  if (st.public) return ['ลิงก์ยังไม่ขึ้น', (st.pubErr || 'ยังเปิดลิงก์ไม่ได้') + (shut ? ', ' + shut[1] : ' ระหว่างนี้ใช้ Wi-Fi เดียวกันได้'), !!shut];
  return shut ? [...shut, true] : ['ต่อ Wi-Fi เดียวกัน', 'ต้องต่อ Wi-Fi เดียวกับเครื่องนี้', false];
}
export const fixDoor = () => h('button', { class: 'btn go', style: 'align-self:flex-start', onclick: async (e) => { const b = e.currentTarget; b.disabled = true; toast('ถ้า Windows ถาม ให้กด ใช่', 6000); try { await api('/api/door/fix', {}); toast('อนุญาตแล้ว ลองสแกนใหม่ได้เลย', 5000); } catch (x) { toast(x.message, 7000); } b.disabled = false; } }, 'อนุญาตให้มือถือเข้า');
// เนื้อที่ไม่มีเวลา เครื่องหลักกะเวลามาให้ (est) ใช้วิ่งได้เหมือนเนื้อที่มีเวลา
export const timed = (l) => { if (l.est && l.lines.length) { l.status = 'ok'; l.lines.est = true; } return l; };
export const tapLine = (ly) => async (line) => { const l = ly(); try { await api('/api/lyrics/tap', { key: l.key, k: line.k, pos: position() }); toast('ตรงท่อนนี้แล้ว จำไว้ให้ครั้งหน้า'); } catch (e) { toast(e.message, 4500); } };
export async function loadLyrics() { try { return timed(await api('/api/lyrics')); } catch { return { status: 'none', lines: [], offset: 0 }; } }

// ช่องค้นหา ใช้ทั้งมือถือแขกและหน้าควบคุม
// หมวดเพลงพร้อมใช้ มากับโปรแกรม ไม่ใช้โควตาค้นหา
let packs = null, packsAt = 0, packsRev;
export function ready() {
  if (!packs || packsRev !== live.st?.catsRev || Date.now() - packsAt > 600000) { packsAt = Date.now(); packsRev = live.st?.catsRev; packs = api('/api/ready').then((r) => r.cats).catch((e) => { packs = null; throw e; }); }
  return packs;
}
export const cats = (l, open) => h('div', { class: 'moods' }, l.map((c) => h('button', { 'data-cat': c.id, style: `background:linear-gradient(120deg,${c.bg});color:${c.fg}`, onclick: () => open(c) }, h('b', {}, c.name), h('span', {}, c.songs.length + ' เพลง'))));
export function searchView(root, { host, flyTo, keep, added }) {
  const input = h('input', { type: 'search', id: 'find', enterkeyhint: 'search', autocomplete: 'off', placeholder: 'ค้นหาใน YouTube หรือวางลิงก์', 'aria-label': 'ค้นหาใน YouTube หรือวางลิงก์' });
  const out = h('div', { class: 'search', 'aria-live': 'polite' }); let turn = 0, timer, only = '', last = null, home = null, watch = null, moved = false;
  document.addEventListener('scroll', () => { moved = true; }, { capture: true, passive: true });
  root.classList.add('search'); root.append(h('div', { class: 'find' }, input, icon('search', 22)), out);
  const btns = new Set();
  const paint = (b) => { const st = live.st || { queue: [] }, v = b.vid, inq = st.queue.some((q) => q.vid === v), now = st.now?.vid === v; b.disabled = inq || now; b.dataset.s = now ? 'now' : inq ? 'in' : 'add'; b.textContent = now ? 'กำลังเล่น' : inq ? 'อยู่ในคิว' : 'เพิ่ม'; };
  const add = (s, next) => {
    const b = h('button', { class: 'btn sm' + (next ? '' : ' go'), 'aria-label': (next ? 'เล่นถัดไป ' : 'เพิ่มเพลง ') + s.title }); b.vid = s.vid;
    b.onclick = async () => { b.disabled = true; try { fly(b); await api('/api/add', { vid: s.vid, next: !!next }); added?.(s); } catch (e) { toast(e.message, 4500); } if (!next) paint(b); else b.disabled = false; };
    if (next) b.textContent = 'ถัดไป'; else { btns.add(b); paint(b); } return b;
  };
  function fly(b) {
    const t = flyTo?.(); if (!t || still()) return; const a = b.getBoundingClientRect(), z = t.getBoundingClientRect(), d = h('div', { class: 'fly' }); document.body.append(d);
    const x0 = a.left + a.width / 2 - 13, y0 = a.top + a.height / 2 - 13, x1 = z.left + z.width / 2 - 13, y1 = z.top + 8, k = [];
    for (let i = 0; i <= 14; i++) { const f = i / 14; k.push({ transform: `translate(${x0 + (x1 - x0) * f}px,${y0 + (y1 - y0) * f * f - Math.sin(Math.PI * f) * 80}px) scale(${1.2 - f * .5})` }); }
    d.animate(k, { duration: 760 }).onfinish = () => { d.remove(); t.animate([{ transform: 'none' }, { transform: 'translateY(-8px) scale(1.1)' }, { transform: 'none' }], { duration: 480, easing: 'ease-out' }); };
  }
  const shot = (s, ...x) => h('div', { class: 'shot' }, pic(s), s.dur ? h('span', {}, clock(s.dur)) : null, ...x);
  const stow = (s) => keep && h('button', { class: 'ic', 'aria-label': 'ใส่หมวดหรือเพลย์ลิสต์ ' + s.title, title: 'ใส่หมวดหรือเพลย์ลิสต์', onclick: () => keep(s) }, icon('stack', 20));
  const hit = (s) => h('li', { class: 'hit' }, pic(s), h('div', { class: 'm' }, h('b', { class: 'cut' }, s.title), h('div', { class: 'sub cut' }, [s.channel, s.dur ? clock(s.dur) : ''].filter(Boolean).join(', '))), stow(s), add(s));
  const show = (...x) => { out.replaceChildren(...x.flat().filter(Boolean)); };
  const note = (t, ...x) => h('div', { class: 'note' }, h('p', {}, t), ...x);

  async function drawHome() {
    const me = ++turn; if (home) show(home());
    let d, rd; try { [d, rd] = await Promise.all([api('/api/home'), ready().then((l) => host ? l : l.filter((c) => c.songs.length)).catch(() => [])]); } catch (e) { if (me === turn) show(note(e.message)); return; } if (me !== turn) return;
    const recs = () => [['สำหรับคุณ', d.you || []], ['เข้ากับปาร์ตี้ตอนนี้', d.picks]].flatMap(([t, l]) => l.length ? [h('h2', {}, t),
      h('ul', { class: 'rail' }, l.map((s) => h('li', {}, (() => { const e = shot({ ...s, dur: 0 }), b = add(s); b.className = 'btn sm'; e.append(b); return e; })(), h('b', { class: 'cut' }, s.title), h('div', { class: 'sub cut' }, s.why))))] : []);
    const moods = () => [rd.length > 0 && h('h2', {}, 'เลือกตามหมวด'),
      rd.length > 0 && cats(rd, (c) => category(c, rd))];
    home = () => [
      !live.st?.hasKey && note(host ? 'ใส่ YouTube API key ในแท็บตั้งค่า เพื่อเปิดการค้นหา ระหว่างนี้วางลิงก์คลิปได้เลย' : 'ตอนนี้เพิ่มเพลงได้ด้วยการวางลิงก์คลิปจาก YouTube'),
      ...(host ? [recs, moods] : [moods, recs]).flatMap((f) => f()), // มือถือเห็นหมวดก่อน กดเลือกได้เลยโดยไม่ต้องพิมพ์
      d.hits.length > 0 && h('h2', {}, 'เพลงฮิตในไทย'), d.hits.length > 0 && h('ul', { class: 'hits' }, d.hits.map(hit))
    ];
    show(home());
  }
  function results() {
    const LIVE = /แสดงสด|บันทึกสด|คอนเสิร์ต|concert|\blive\b/i, COVER = /\bcover|คัฟเวอร์|reaction/i, KARA = /คาราโอเกะ|karaoke|แสดงสด/i, kind = { '': () => true, kara: (s) => s.kara, live: (s) => !s.kara && LIVE.test(s.title), orig: (s) => !s.kara && !LIVE.test(s.title) && !COVER.test(s.title) };
    const cur = last, mine = () => cur === last && ul.isConnected, pool = () => only === 'mix' ? cur.mix : cur.songs.filter((s) => s.head ? !only : kind[only](s)), songs = (l) => l.filter((s) => !s.head).length;
    const n = (k) => cur.songs.filter((s) => !s.head && kind[k](s)).length, bar = h('div', { class: 'chips' }), end = h('div', { class: 'end' }), eye = h('i', { 'aria-hidden': 'true' }), ul = h('ul', { class: 'cards' }); let at = 0, busy = false, stuck = false;
    const chips = () => bar.replaceChildren(...[cur.name && h('button', { class: 'btn sm go', onclick: () => { last = null; drawHome(); }, 'aria-label': 'ปิด ' + cur.name }, cur.name, icon('x', 16)),
      ...[['ทั้งหมด', ''], n('orig') > 0 && n('orig') < n('') && ['ต้นฉบับ', 'orig'], !cur.artist && ['คาราโอเกะ', 'kara'], n('live') > 0 && ['แสดงสด', 'live'], cur.mix.length > 0 && [`คลิปรวมเพลง ${cur.mix.length}`, 'mix']].filter(Boolean).map(([t, v]) => h('button', { class: 'btn sm' + (only === v ? ' on' : ''), 'aria-pressed': String(only === v), onclick: () => { only = v; results(); } }, t))].filter(Boolean));
    const card = (s, i) => s.head ? h('li', { class: 'mid' }, h('h2', {}, s.head)) : h('li', { class: 'card', style: `animation-delay:${Math.min(i, 8) * 60}ms` }, shot(s), h('div', { class: 'cap' }, h('div', {}, h('b', { class: 'two' }, s.title), h('div', { class: 'sub' }, s.chId ? h('button', { class: 'chan', 'aria-label': 'ดูเพลงทั้งหมดของ ' + s.channel, onclick: () => artist(s) }, s.channel) : s.channel, s.views ? ', ' + views(s.views) : '')), stow(s), host && add(s, true), add(s)));
    const paging = () => cur.next > 0 && (!only || only === 'orig' || KARA.test(cur.q)); // ตัวกรองคาราโอเกะและแสดงสด ค้นใหม่ตรง ๆ ได้ผลมากกว่าไล่ทีละหน้า
    const btn = (t, f) => h('button', { class: 'btn', onclick: f }, t);
    // เติมทีละ 20 เพลงเมื่อเลื่อนใกล้ถึงท้าย หน้าที่ใช้โควตาจะโหลดเองต่อเมื่อเลื่อนลงมาจริง
    const grow = () => { const l = pool(), x = l.slice(at, at + 20); ul.append(...x.map(card)); at += x.length; foot(); };
    const foot = () => {
      const more = at < pool().length; watch.unobserve(eye); end.replaceChildren(...[eye, ...(more ? [] : busy ? [h('p', { class: 'sub', role: 'status' }, 'กำลังโหลดเพิ่ม')] : cur.note ? [h('p', { class: 'sub' }, cur.note)]
        : paging() ? [btn('โหลดเพิ่ม', load)] : (only === 'kara' || only === 'live') && !cur.local && !cur.artist ? [btn(only === 'kara' ? 'หาคาราโอเกะเพิ่ม' : 'หาแสดงสดเพิ่ม', () => run(cur.q + (only === 'kara' ? ' คาราโอเกะ' : ' แสดงสด')))]
        : at ? [h('p', { class: 'sub' }, `ครบแล้ว ${songs(pool())} เพลง`)] : []), !cur.local && at > 0 && h('p', { class: 'sub' }, 'ผลการค้นหาจาก YouTube')].filter(Boolean)); if (more || !stuck && paging()) watch.observe(eye);
    };
    const load = async () => {
      if (busy || !mine()) return; busy = true; const had = songs(pool()), free = cur.free; foot();
      try {
        const r = await api('/api/search?page=' + cur.next + '&q=' + encodeURIComponent(cur.q)); if (cur !== last) return;
        const seen = new Set([...cur.songs, ...cur.mix].map((s) => s.vid)), fresh = (l) => (l || []).filter((s) => !seen.has(s.vid) && seen.add(s.vid)), l = fresh(r.songs);
        if (l.length && r.head) cur.songs.push({ head: r.head }); if (l.length && !r.head && cur.songs.some((s) => s.head) && !cur.back) { cur.back = true; cur.songs.push({ head: 'ผลจาก YouTube ต่อ' }); }
        cur.songs.push(...l); cur.mix.push(...fresh(r.mix)); cur.next = r.next; cur.free = r.free; cur.note = r.note || ''; if (!free) { moved = false; stuck = songs(pool()) - had < 6; }
      } catch (e) { stuck = true; toast(e.message, 4500); }
      busy = false; if (mine()) { chips(); grow(); }
    };
    watch?.disconnect(); watch = new IntersectionObserver((es) => { if (!es.some((e) => e.isIntersecting) || !mine()) return; if (at < pool().length) grow(); else if (paging() && !stuck && (cur.free || moved)) load(); });
    chips(); show(bar, cur.local && note(cur.local + ' ตอนนี้แสดงเพลงที่มีในเครื่อง เพิ่มเข้าคิวได้ตามปกติ'), ul, !pool().length && !paging() && note(only ? 'ไม่มีแบบนี้ในผลชุดนี้' : 'ไม่พบเพลงนี้ใน YouTube ลองพิมพ์ให้สั้นลง หรือวางลิงก์คลิป'), end); grow();
  }
  // หมวดพร้อมใช้: สลับหมวดได้จากแถบบน เพลงขึ้นทันที
  function category(c, all) {
    clearTimeout(timer); turn++; only = ''; input.value = ''; last = { songs: c.songs, mix: [], q: c.q, name: c.name, cat: c.id }; (root.closest('section') || root).scrollTop = 0;
    const bar = h('div', { class: 'chips' }, h('button', { class: 'btn sm', onclick: () => { last = null; drawHome(); }, 'aria-label': 'กลับไปหน้าค้นหา' }, icon('x', 16)), ...all.map((x) => h('button', { class: 'btn sm' + (x === c ? ' go' : ''), 'aria-pressed': String(x === c), onclick: () => category(x, all) }, x.name)));
    show(bar, h('div', { class: 'head' }, h('h2', {}, c.name), host && c.songs.length > 0 && h('button', { class: 'btn sm fix', onclick: () => act(api('/api/sets/do', { do: 'queue', id: c.id }).then((r) => toast(r.count ? `ใส่คิวแล้ว ${r.count} เพลง` : 'ทุกเพลงอยู่ในคิวแล้ว'))) }, 'ใส่คิวทั้งหมวด')),
      h('ul', { class: 'hits' }, c.songs.map(hit)), live.st?.hasKey && h('button', { class: 'btn', onclick: () => run(c.q, c.name) }, icon('search', 19), 'หาเพิ่มใน YouTube'));
    const on = bar.querySelector('.go'); bar.scrollLeft = on.offsetLeft - bar.offsetLeft - 60;
  }
  async function run(q, name) {
    q = q.trim(); if (!q) return; clearTimeout(timer); const me = ++turn; only = ''; if (!name) input.value = q; input.blur();
    show(h('div', { role: 'status', 'aria-label': 'กำลังค้นหาใน YouTube', class: 'cards' }, [0, 1, 2].map((i) => h('div', { class: 'ghost', style: `animation-delay:${i * .2}s` }, h('div', { class: 'shot' })))));
    try { const r = await api('/api/search?q=' + encodeURIComponent(q)); if (me !== turn) return; last = { songs: r.songs, mix: r.mix || [], q, name, local: r.local, next: r.next || 0, free: r.free }; moved = false; results(); }
    catch (e) { if (me === turn) show(note(e.message, h('button', { class: 'btn', style: 'margin-top:14px', onclick: () => run(q, name) }, 'ลองอีกครั้ง'))); }
  }
  // เพลงทั้งหมดจากช่องของศิลปิน
  async function artist(s) {
    clearTimeout(timer); const me = ++turn; only = ''; input.blur(); (root.closest('section') || root).scrollTop = 0;
    show(h('div', { role: 'status', 'aria-label': 'กำลังดึงเพลงของ ' + s.channel, class: 'cards' }, [0, 1, 2].map((i) => h('div', { class: 'ghost', style: `animation-delay:${i * .2}s` }, h('div', { class: 'shot' })))));
    try { const r = await api('/api/artist?ch=' + encodeURIComponent(s.chId)); if (me !== turn) return; last = { songs: r.songs, mix: [], q: s.channel, name: 'เพลงของ ' + s.channel, artist: true }; results(); }
    catch (e) { if (me === turn) show(note(e.message, h('button', { class: 'btn', style: 'margin-top:14px', onclick: () => artist(s) }, 'ลองอีกครั้ง'))); }
  }
  const put = (t) => { input.value = t; input.oninput(); };
  input.oninput = () => {
    clearTimeout(timer); const q = input.value.trim(); if (!q) { last = null; drawHome(); return; }
    if (/youtu\.?be/.test(q) && /[\w-]{11}/.test(q)) { timer = setTimeout(() => run(q), 250); return; }
    const me = ++turn, ask = (t) => h('button', { class: 'ask', onclick: () => run(t) }, icon('search', 20), h('span', { class: 'cut' }, t));
    const base = [ask(q), ask(q + ' คาราโอเกะ')]; if (!last?.typing) show(base);
    last = { typing: true };
    timer = setTimeout(async () => { try { const r = await api('/api/suggest?q=' + encodeURIComponent(q)); if (me === turn) show(r.fix && h('button', { class: 'ask fix2', onclick: () => put(r.fix) }, icon('search', 20), h('span', { class: 'cut' }, 'หมายถึง ', h('b', {}, r.fix), ' ใช่ไหม')), base, r.people.length > 0 && h('div', { class: 'chips' }, r.people.map((p) => h('button', { class: 'btn sm', 'data-who': p.name, onclick: () => put(p.name) }, `${p.name} ${p.n} เพลง`))), r.songs.length > 0 && h('h2', { style: 'margin-top:6px' }, 'มีในเครื่องแล้ว'), r.songs.length > 0 && h('ul', { class: 'hits' }, r.songs.map(hit))); } catch {} }, 180);
  };
  input.onkeydown = (e) => { if (e.key === 'Enter' && !e.isComposing) { e.preventDefault(); run(input.value); } };
  let keyed;
  return { home: drawHome, sync(st) { btns.forEach((b) => b.isConnected ? paint(b) : btns.delete(b)); if (keyed !== st.hasKey && !last && !input.value) drawHome(); keyed = st.hasKey; }, idle: () => !last && !input.value };
}

// หน้าใส่รหัสสำหรับเครื่องอื่นที่ไม่ใช่เครื่องหลัก
export async function hostOnly(title) {
  const me = await api('/api/me'); if (me.host) return;
  await new Promise((ok) => {
    const i = h('input', { type: 'password', inputmode: 'numeric', autocomplete: 'off', id: 'pin', 'aria-label': 'รหัสเจ้าของงาน', placeholder: 'รหัส' });
    const f = h('form', { class: 'gate', onsubmit: async (e) => { e.preventDefault(); try { await api('/api/pin', { pin: i.value }); f.remove(); ok(); } catch (x) { toast(x.message); i.select(); } } },
      h('h1', { style: 'font-size:34px' }, title), h('p', {}, 'ใส่รหัสเจ้าของงาน ดูได้ในแท็บตั้งค่าบนเครื่องหลัก'), i, h('button', { class: 'btn go' }, 'เข้าใช้งาน'));
    document.body.append(f); i.focus();
  });
}
export function qr(text) {
  const q = globalThis.qrcode(0, 'M'); q.addData(text); q.make(); const n = q.getModuleCount(); let d = '';
  for (let r = 0; r < n; r++) for (let c = 0; c < n; c++) if (q.isDark(r, c)) d += `M${c} ${r}h1.02v1.02h-1.02z`;
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS(s.namespaceURI, 'path');
  s.setAttribute('viewBox', `0 0 ${n} ${n}`); s.setAttribute('role', 'img'); s.setAttribute('aria-label', 'คิวอาร์สำหรับเข้าห้องเพลง'); p.setAttribute('d', d); p.setAttribute('fill', '#2A1245'); s.append(p); return s;
}
export function sw(label, get, set) { const b = h('button', { class: 'sw', role: 'switch' }, h('span', {}, label), h('i')); b.draw = () => b.setAttribute('aria-checked', String(!!get())); b.onclick = () => act(set(!get())); return b; }
// แถว "เล่นต่อเอง" ที่ท้ายคิว
export function upRow(s, ...more) { return h('div', { class: 'q up' }, pic(s), h('div', { class: 'm' }, h('b', { class: 'cut' }, s.title), h('div', { class: 'who' }, face('', 'auto'), h('span', { class: 'cut' }, 'เล่นต่อเอง: ' + s.why))), ...more); }
export const ctl = (d, x = {}) => api('/api/ctl', { do: d, ...x });

// เซฟลิงก์ไว้หน้าจอ: เสนอที่อยู่ชื่อเครื่องเมื่อลองจากมือถือเครื่องนี้แล้วเปิดได้จริงเท่านั้น
export const saved = () => navigator.standalone === true || matchMedia('(display-mode: standalone)').matches;
export async function saveHome(name) {
  const st = live.st || {}, ios = /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1), android = /Android/.test(navigator.userAgent), inapp = /\bLine\/|FBAN|FBAV|Instagram/.test(navigator.userAgent);
  const d = h('dialog', { class: 'save', 'aria-label': 'เซฟไว้หน้าจอ' }), box = h('div', {}), close = h('button', { class: 'btn', onclick: () => d.close() }, 'ปิด'); d.onclose = () => d.remove();
  d.append(h('img', { src: '/assets/icon-180.png', alt: '', width: 76, height: 76 }), h('h2', {}, 'เซฟไว้หน้าจอ'), box, close); document.body.append(d); d.showModal();
  const steps = (...l) => h('ol', {}, l.map((t) => h('li', {}, ...[t].flat()))), b = (t) => h('b', {}, t);
  const how = () => inapp ? steps(['เปิดหน้านี้ใน ', b(ios ? 'Safari' : 'Chrome'), ' ก่อน'], 'แล้วกดเซฟไว้หน้าจออีกครั้ง') : ios ? steps(['กดปุ่ม ', b('แชร์'), ' ใน Safari'], ['เลือก ', b('เพิ่มไปยังหน้าจอโฮม')], ['กด ', b('เพิ่ม')]) : android ? steps(['กดเมนู ', b('จุดสามจุด'), ' ใน Chrome'], ['เลือก ', b('เพิ่มลงในหน้าจอหลัก')], ['กด ', b('เพิ่ม')]) : steps(['กดเมนู ', b('จุดสามจุด'), ' ใน Chrome'], ['เลือก ', b('แคสต์ บันทึก และแชร์')], ['กด ', b('สร้างทางลัด')]);
  const here = location.hostname, ip = /^[\d.]+$/.test(here);
  if (location.protocol === 'https:') { box.replaceChildren(h('p', {}, 'ลิงก์นี้เปลี่ยนทุกครั้งที่เปิดโปรแกรม เซฟไว้แล้วครั้งหน้าจะเปิดไม่ได้ ให้ต่อ Wi-Fi เดียวกับคอมแล้วสแกนคิวอาร์สำหรับเซฟที่หน้าปาร์ตี้')); return; }
  if (!ip || here === '127.0.0.1') { box.replaceChildren(how()); return; }
  box.replaceChildren(h('p', { role: 'status' }, 'กำลังหาลิงก์ที่ใช้ได้ยาว ๆ')); let ok = false;
  if (st.home) try { const c = new AbortController(), t = setTimeout(() => c.abort(), 5000); await fetch(st.home + '/healthz', { mode: 'no-cors', cache: 'no-store', signal: c.signal }); clearTimeout(t); ok = true; } catch {}
  if (!d.open) return;
  box.replaceChildren(...(ok ? [h('p', {}, 'เปิดลิงก์ประจำเครื่องก่อน แล้วค่อยเซฟ ลิงก์นี้ใช้ได้ต่อแม้คอมได้เลขใหม่จากเราเตอร์'), h('a', { class: 'btn go', href: st.home + location.pathname + '?save=1' + (name ? '&name=' + encodeURIComponent(name) : '') }, 'เปิดลิงก์ประจำเครื่อง')]
    : [how(), h('p', { class: 'sub' }, 'ถ้าเราเตอร์เปลี่ยนเลขให้คอม ไอคอนนี้จะเปิดไม่ได้ ให้สแกนคิวอาร์แล้วเซฟใหม่')]));
}
