// วงล้อปาร์ตี้ ใช้ทั้งจอทีวี (เต็มจอ) และหน้าควบคุม (วงเล็ก) ผลมาจากเครื่องหลัก หน้านี้แค่หมุนไปหยุดตรงนั้น
import { h, still } from '/assets/app.js';
import { play } from '/assets/eve.js';

const C = ['#FF3D6E', '#FFB020', '#7A3FF2', '#19C39A', '#FF7A2F', '#2F8CFF', '#E23BC4', '#FFD84A'], DARK = new Set(['#FFB020', '#19C39A', '#FFD84A']), TAU = Math.PI * 2, R = Math.random;
export const KIND = {
  drink: ['ดื่ม', 'M6 3 H18 L16.4 20 H7.6Z M6.9 10 H17.1', 'เปลี่ยนเป็นน้ำอัดลม หรือขอข้ามได้'],
  cash: ['เงินจากเจ้าภาพ', 'M12 3 a9 9 0 1 0 .01 0 M9.5 7.5 V16.5 H12.8 a2.4 2.4 0 0 0 0 -4.8 H9.5 H12.3 a2.1 2.1 0 0 0 0 -4.2 H9.5 M11.3 5.8 V18.2', 'รับจากเจ้าภาพได้เลย'],
  game: ['เกม', 'M12 3 L14.7 8.8 L21 9.6 L16.4 14 L17.6 20.3 L12 17.2 L6.4 20.3 L7.6 14 L3 9.6 L9.3 8.8Z', 'ทุกคนช่วยเชียร์หน่อย']
};
export function kindIcon(k, size = 24) {
  const N = 'http://www.w3.org/2000/svg', s = document.createElementNS(N, 'svg'), p = document.createElementNS(N, 'path'); for (const [a, v] of Object.entries({ viewBox: '0 0 24 24', width: size, height: size, 'aria-hidden': 'true' })) s.setAttribute(a, v);
  for (const [a, v] of Object.entries({ d: (KIND[k] || KIND.game)[1], fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' })) p.setAttribute(a, v); s.append(p); return s;
}
// ช่องน้อยเกินไปวงล้อดูโล่ง วนรายการซ้ำให้เต็มวง โอกาสยังเท่ากันทุกช่อง
const fill = (l) => { const n = Math.max(1, l.length < 6 ? Math.ceil(6 / Math.max(1, l.length)) : 1); return Array.from({ length: n }, () => l).flat(); };
const ease = (p) => p < .06 ? 27.19 * p * p : 1 - .9021 * Math.pow((1 - p) / .94, 3.4); // ออกตัวเร็ว แล้วค่อย ๆ หมดแรงแบบลุ้น

// แผ่นวงล้อ วาดครั้งเดียวแล้วหมุนทั้งภาพ จอ 4K ก็ลื่น
function disc(list, px) {
  const c = document.createElement('canvas'); c.width = c.height = px; const g = c.getContext('2d'), r = px / 2, n = list.length, s = TAU / n; g.translate(r, r);
  for (let i = 0; i < n; i++) {
    let col = C[i % C.length]; if (i === n - 1 && n % C.length === 1) col = C[4]; g.beginPath(); g.moveTo(0, 0); g.arc(0, 0, r * .9, i * s, (i + 1) * s); g.closePath(); g.fillStyle = col; g.fill();
    const q = g.createRadialGradient(0, 0, r * .1, 0, 0, r * .9); q.addColorStop(0, 'rgba(255,255,255,.3)'); q.addColorStop(.55, 'rgba(255,255,255,0)'); q.addColorStop(1, 'rgba(30,0,60,.3)'); g.fillStyle = q; g.fill();
    g.strokeStyle = 'rgba(255,255,255,.55)'; g.lineWidth = Math.max(1, px * .0022); g.stroke();
    g.save(); g.rotate((i + .5) * s); g.textAlign = 'right'; g.textBaseline = 'middle'; g.fillStyle = DARK.has(col) ? '#2A1245' : '#fff';
    const t = list[i], room = r * .62; let f = Math.min(r * .125, r * .78 * s * .62); g.font = `600 ${f}px Mitr,Anuphan,sans-serif`; const w = g.measureText(t).width;
    if (w > room) { f = Math.max(f * room / w * .97, r * .036); g.font = `600 ${f}px Mitr,Anuphan,sans-serif`; } let x = t; while (x.length > 2 && g.measureText(x + '…').width > room * 1.02 && g.measureText(x).width > room) x = x.slice(0, -1); g.fillText(x === t ? t : x + '…', r * .85, f * .06); g.restore();
  }
  return c;
}

export function wheelView({ sound = false, volume = () => 100 } = {}) {
  const cv = h('canvas', { class: 'wh', 'aria-hidden': 'true' }), g = cv.getContext('2d'); let list = [], img = null, size = 0, dpr = 1, rot = R() * TAU, spin = null, id = 0, peg = 0, bend = 0, glow = 0, won = -1, bits = [], last = 0;
  function fit() { const w = Math.round(cv.clientWidth); if (!w) return false; const d = Math.min(2, devicePixelRatio || 1, 1500 / w); if (w === size && d === dpr && img) return true; size = w; dpr = d; cv.width = cv.height = Math.round(w * d); img = disc(list.length ? list : [' ', ' ', ' ', ' ', ' ', ' '], Math.round(w * d * .92)); return true; }
  function draw(t) {
    if (!fit()) return; const W = cv.width, m = W / 2, r = W * .46, dt = Math.min(.05, (t - last) / 1000 || 0); last = t; g.setTransform(1, 0, 0, 1, 0, 0); g.clearRect(0, 0, W, W); g.save(); g.translate(m, m);
    g.shadowColor = 'rgba(20,0,50,.5)'; g.shadowBlur = W * .03; g.fillStyle = '#4A1B6B'; g.beginPath(); g.arc(0, 0, r, 0, TAU); g.fill(); g.shadowBlur = 0;
    g.save(); g.rotate(rot); g.drawImage(img, -r, -r, r * 2, r * 2); g.restore();
    if (won >= 0 && glow > 0) { const s = TAU / list.length, a = rot + won * s; g.save(); g.fillStyle = `rgba(12,2,34,${.58 * glow})`; g.beginPath(); g.moveTo(0, 0); g.arc(0, 0, r * .9, a + s, a + TAU); g.closePath(); g.fill(); g.strokeStyle = `rgba(255,246,214,${glow * (.75 + .25 * Math.sin(t / 130))})`; g.lineWidth = r * .02; g.lineJoin = 'round'; g.beginPath(); g.moveTo(0, 0); g.arc(0, 0, r * .9, a, a + s); g.closePath(); g.stroke(); g.restore(); }
    const e = g.createLinearGradient(-r, -r, r, r); e.addColorStop(0, '#FFF0B8'); e.addColorStop(.3, '#E59A2C'); e.addColorStop(.52, '#FFF3C4'); e.addColorStop(.75, '#C9731F'); e.addColorStop(1, '#FFDF8A'); g.strokeStyle = e; g.lineWidth = r * .095; g.beginPath(); g.arc(0, 0, r * .945, 0, TAU); g.stroke();
    const N = 24, on = spin ? Math.floor(t / 90) : Math.floor(t / 420); for (let i = 0; i < N; i++) { const a = i / N * TAU, lit = won >= 0 ? Math.floor(t / 160) % 2 === i % 2 : (i + on) % 3 === 0; g.beginPath(); g.arc(Math.cos(a) * r * .945, Math.sin(a) * r * .945, r * .021, 0, TAU); g.fillStyle = lit ? '#FFFDF2' : '#A8551A'; if (lit) { g.shadowColor = '#FFE28A'; g.shadowBlur = r * .06; } g.fill(); g.shadowBlur = 0; }
    const k = g.createRadialGradient(-r * .05, -r * .06, 0, 0, 0, r * .17); k.addColorStop(0, '#FFF9E2'); k.addColorStop(.5, '#FFC95A'); k.addColorStop(1, '#C46A1A'); g.fillStyle = k; g.beginPath(); g.arc(0, 0, r * .16, 0, TAU); g.fill(); g.fillStyle = '#4A1B6B'; g.beginPath(); for (let i = 0; i < 10; i++) { const a = i * TAU / 10 - TAU / 4, q = i % 2 ? r * .036 : r * .082; g.lineTo(Math.cos(a) * q, Math.sin(a) * q); } g.closePath(); g.fill();
    bend *= Math.pow(.0008, dt); g.save(); g.translate(r * .995, 0); g.rotate(bend); g.shadowColor = 'rgba(20,0,50,.55)'; g.shadowBlur = r * .04; const p = g.createLinearGradient(0, -r * .09, 0, r * .09); p.addColorStop(0, '#FFFFFF'); p.addColorStop(1, '#FFD3DD'); g.fillStyle = p; g.beginPath(); g.moveTo(-r * .125, 0); g.quadraticCurveTo(-r * .02, -r * .035, r * .01, -r * .085); g.arc(0, 0, r * .085, -TAU / 4, TAU / 4); g.quadraticCurveTo(-r * .02, r * .035, -r * .125, 0); g.fill(); g.shadowBlur = 0; g.fillStyle = '#FF3D6E'; g.beginPath(); g.arc(r * .005, 0, r * .034, 0, TAU); g.fill(); g.restore();
    bits = bits.filter((b) => { b.l -= dt; b.vy += r * 1.1 * dt; b.vx *= 1 - dt; b.x += b.vx * dt; b.y += b.vy * dt; b.a += b.v * dt; if (b.l <= 0) return false; g.save(); g.globalAlpha = Math.min(1, b.l * 1.5); g.translate(b.x, b.y); g.rotate(b.a); g.scale(1, Math.cos(b.a * 1.6)); g.fillStyle = b.c; g.fillRect(-b.s / 2, -b.s / 3, b.s, b.s * .66); g.restore(); return true; }); g.restore();
  }
  function step(t) {
    id = requestAnimationFrame(step); if (!cv.offsetParent) return;
    if (spin) {
      const p = Math.min(1, (performance.now() - spin.t) / spin.dur); rot = spin.from + (spin.to - spin.from) * ease(p); const s = TAU / list.length, at = Math.floor((rot - 1e-9) / s); if (at !== peg) { peg = at; bend = -.34; if (sound && !still()) play('peg', .5 * volume() / 100, .92 + .16 * p, .035); }
      if (p >= 1) { const d = spin.done; spin = null; land(); d?.(); }
    }
    if (won >= 0) glow = Math.min(1, glow + .05); draw(t);
  }
  function land() { const r = cv.width * .46; if (!still()) for (let i = 0; i < 150; i++) { const a = R() * TAU, v = r * (.5 + R() * 1.5); bits.push({ x: 0, y: 0, vx: Math.cos(a) * v, vy: Math.sin(a) * v - r * .7, a: R() * 6, v: (R() - .5) * 14, s: r * (.02 + R() * .03), c: C[Math.floor(R() * C.length)], l: 1.2 + R() * 1.6 }); } }
  const set = (l) => { const n = fill(l); if (n.join('\n') === list.join('\n')) return false; list = n; img = null; return true; };
  document.fonts?.ready.then(() => { img = null; }); id = requestAnimationFrame(step);
  return {
    el: cv, get spinning() { return !!spin; }, get at() { const s = TAU / list.length; return list[((Math.floor((TAU - rot % TAU) % TAU / s)) % list.length + list.length) % list.length]; },
    idle(l) { if (spin) return; won = -1; glow = 0; bits = []; set(l); },
    // เลือกช่องที่ชี้ แล้วหมุนให้ไปหยุดตรงนั้นพอดี ตัวชี้อยู่ขวา (มุม 0)
    go(w, { now = false, done } = {}) {
      set(w.list); won = -1; glow = 0; bits = []; const n = w.list.length, reps = list.length / n, i = w.pick + n * Math.floor(R() * reps), s = TAU / list.length, stop = TAU - (i + w.turn) * s; rot = ((rot % TAU) + TAU) % TAU;
      const to = stop + TAU * (Math.ceil((rot - stop) / TAU) + 7), fin = () => { won = i; done?.(); };
      if (now || still()) { spin = null; rot = to; won = i; glow = 1; if (!now) land(); done?.(); } else { peg = Math.floor(rot / s); spin = { from: rot, to, t: performance.now(), dur: w.dur, done: fin }; }
    }
  };
}

// จอทีวี: วงล้ออยู่ซ้าย ผลอยู่ขวาบน วิดีโออยู่ขวาล่าง ไม่มีอะไรทับวิดีโอ
export function wheelStage({ close, again, volume }) {
  const v = wheelView({ sound: true, volume }), top = h('p', { id: 'wht' }), who = h('p', { id: 'whw' }), out = h('div', { id: 'who', class: 'd', role: 'status' }), sub = h('p', { id: 'whs' });
  const el = h('div', { id: 'wheel', hidden: true }, h('div', { id: 'whl' }, v.el), h('div', { id: 'whr' }, top, who, out, sub), h('div', { id: 'whb' }, h('button', { class: 'btn', onclick: again }, 'หมุนอีกครั้ง'), h('button', { class: 'btn', onclick: close }, 'กลับหน้าปกติ'))); document.body.append(el); let cur = '', seen = '';
  const tell = (w, end) => {
    top.textContent = w.kind === 'who' ? 'ใครจะโดน' : w.who ? 'รางวัลของ' : 'หมุนได้อะไร'; who.textContent = w.kind === 'what' ? w.who || '' : ''; who.hidden = !who.textContent; const t = w.list[w.pick], k = w.kinds?.[w.pick]; el.classList.toggle('end', end);
    if (!end) { out.replaceChildren(); sub.textContent = 'ลุ้นไปด้วยกัน'; return; }
    out.style.setProperty('--n', String(Math.max(5, [...t.replace(/[\u0E31\u0E34-\u0E3A\u0E47-\u0E4E]/g, '')].length))); out.replaceChildren(...(k ? [kindIcon(k, 64)] : []), h('b', {}, t)); sub.textContent = k ? KIND[k][2] : w.more ? 'เตรียมตัวเลย รางวัลกำลังมา' : 'คนนี้แหละ';
    if (!still()) out.animate([{ transform: 'scale(.4)', opacity: 0 }, { transform: 'scale(1.08)', opacity: 1, offset: .6 }, { transform: 'none' }], { duration: 750, easing: 'cubic-bezier(.16,1,.3,1)' });
  };
  return {
    el, view: v,
    show(w, old) { // old = หมุนไปก่อนที่จอนี้จะเริ่ม บอกผลเลยไม่หมุนซ้ำ
      if (!w) { if (cur) { cur = ''; el.hidden = true; } return; } if (w.id === cur) return; const open = !cur, was = old || seen === w.id; cur = seen = w.id; el.hidden = false; if (open && !still()) el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 500 });
      if (was) { v.go(w, { now: true }); tell(w, true); return; } tell(w, false); v.go(w, { done: () => { if (cur !== w.id) return; tell(w, true); play('win', .75 * volume() / 100); } });
    }
  };
}
