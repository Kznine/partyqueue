// หน้านับถอยหลังปีใหม่เต็มจอบนทีวี ทุกอย่างวาดอยู่หลังวิดีโอ ไม่ทับตัวเล่น
import { h, still, live, qr } from '/assets/app.js';

export const now = () => Date.now() + (['localhost', '127.0.0.1'].includes(location.hostname) ? live.st?.eve?.clock || 0 : 0); // มือถือตั้งเวลาเองอยู่แล้ว แก้เฉพาะคอมเครื่องหลัก
const C = ['#FFD166', '#FF4F6D', '#FFF1C9', '#4FE0CF', '#FF9F45', '#C08BFF', '#7CC4FF'], pickC = () => C[Math.floor(Math.random() * C.length)], R = Math.random, two = (v) => String(v).padStart(2, '0');

export function eveStage({ close, stop }) {
  const cv = h('canvas'), head = h('p', { id: 'eveh' }), num = h('div', { id: 'even', class: 'd' }), sub = h('p', { id: 'eves' }), hint = h('button', { id: 'evet', class: 'btn', hidden: true }, 'แตะตรงนี้หนึ่งครั้งเพื่อเปิดเพลง'), code = h('div', { id: 'eveq' }, h('div'), h('p', {}, 'สแกนเพื่อเพิ่มเพลง')), tag = h('p', { id: 'evev' });
  const stopB = h('button', { class: 'btn', onclick: stop }, 'หยุดซ้อม'), closeB = h('button', { class: 'btn', onclick: close }, 'กลับหน้าปกติ');
  const el = h('div', { id: 'eve', hidden: true }, cv, h('div', { id: 'evef' }), h('div', { id: 'evem' }, head, num, sub, hint), tag, code, h('div', { id: 'eveb' }, stopB, closeB)); document.body.append(el);
  const g = cv.getContext('2d'); let W = 0, H = 0, id = 0, last = 0, P = [], S = [], K = [], rings = [], next = 0, ph = '', since = 0, shown = '', url = '', frac = 0;
  const stars = Array.from({ length: 130 }, () => ({ x: R(), y: R(), r: .5 + R() * 1.7, s: R() * 7 })), gold = Array.from({ length: 70 }, () => ({ x: R(), y: R(), r: 1 + R() * 2.6, s: R() * 7, v: .02 + R() * .05 }));
  const size = () => { const z = Math.min(1, 1600 / innerWidth); W = innerWidth; H = innerHeight; cv.width = W * z; cv.height = H * z; g.setTransform(z, 0, 0, z, 0, 0); g.lineCap = 'round'; }; // จอ 4K วาดที่ 1600 พอ ภาพไม่กระตุก
  const spark = (x, y, a, v, col, o = {}) => P.push({ x, y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, l: 1, d: .6, f: 1.25, gr: 70, w: 3.8, col, ...o });
  function burst(x, y) {
    const k = Math.min(W, H) * (.42 + R() * .3), t = R(), a = pickC(), b = pickC();
    if (t < .22) for (let i = 0; i < 64; i++) spark(x, y, i / 64 * 6.283, k * .8, a, { d: .7 }); // วงแหวน
    if (t < .22) for (let i = 0; i < 26; i++) spark(x, y, R() * 6.283, k * .35 * R(), '#FFF1C9', { d: .8 });
    else if (t < .45) for (let i = 0; i < 80; i++) spark(x, y, R() * 6.283, k * (.25 + .6 * R()), '#FFC861', { d: .34, f: 1.5, gr: 120, w: 2.8 }); // ต้นหลิวทอง
    else for (let i = 0; i < 100; i++) spark(x, y, R() * 6.283, k * Math.sqrt(R()), i % 3 ? a : b, { tw: i % 5 === 0 });
    rings.push({ x, y, r: 0, v: k * 1.1, l: .5, col: '#FFFFFF' });
  }
  const paper = (n, top) => { for (let i = 0; i < n; i++) K.push({ x: R() * W, y: top ? -20 - R() * H * .8 : H + 10, vx: (R() - .5) * 160, vy: top ? 60 + R() * 90 : -H * (.9 + R() * .7), s: 7 + R() * 9, a: R() * 6, va: (R() - .5) * 9, col: pickC(), l: 14 }); };
  function draw(t) {
    const dt = Math.min(.05, (t - last) / 1000); last = t; g.globalCompositeOperation = 'source-over'; g.clearRect(0, 0, W, H); const cx = W / 2, cy = H * (ph === 'ten' ? .5 : .43), u = Math.min(W, H);
    if (ph !== 'go') { // ลำแสงหมุนช้า ๆ หลังตัวเลข
      g.save(); g.translate(cx, cy); g.rotate(t / 16000); const n = 18, L = Math.hypot(W, H) * .62; for (let i = 0; i < n; i++) { g.rotate(6.283 / n); const q = g.createLinearGradient(0, 0, L, 0), o = ph === 'ten' ? .2 : .1; q.addColorStop(0, `rgba(255,209,102,${o})`); q.addColorStop(1, 'rgba(255,79,109,0)'); g.fillStyle = q; g.beginPath(); g.moveTo(0, 0); g.lineTo(L, -L * .07); g.lineTo(L, L * .07); g.fill(); } g.restore();
    }
    g.globalCompositeOperation = 'lighter';
    for (const s of stars) { g.globalAlpha = .2 + .6 * Math.abs(Math.sin(t / 1600 + s.s)); g.fillStyle = '#FFF'; g.fillRect(s.x * W, s.y * H, s.r, s.r); }
    for (const d of gold) { d.y -= d.v * dt * (ph === 'ten' ? 5 : 1); if (d.y < -.02) { d.y = 1.02; d.x = R(); } g.globalAlpha = .25 + .55 * Math.abs(Math.sin(t / 900 + d.s)); g.fillStyle = '#FFD166'; g.beginPath(); g.arc(d.x * W + Math.sin(t / 1500 + d.s) * 14, d.y * H, d.r, 0, 7); g.fill(); }
    if (ph === 'wait' && frac > 0 || ph === 'ten') { // วงนับวินาที
      const r = u * (ph === 'ten' ? .43 : .29), e = -1.5708; g.globalAlpha = .16; g.strokeStyle = '#FFF'; g.lineWidth = u * .012; g.beginPath(); g.arc(cx, cy, r, 0, 7); g.stroke();
      const q = g.createLinearGradient(cx - r, cy - r, cx + r, cy + r); q.addColorStop(0, '#FFE9A8'); q.addColorStop(.5, '#FFB347'); q.addColorStop(1, '#FF4F6D'); g.globalAlpha = 1; g.strokeStyle = q; g.lineWidth = u * .016; g.beginPath(); g.arc(cx, cy, r, e, e + 6.2832 * frac); g.stroke(); const a = e + 6.2832 * frac; g.fillStyle = '#FFF6DC'; g.beginPath(); g.arc(cx + Math.cos(a) * r, cy + Math.sin(a) * r, u * .015, 0, 7); g.fill();
    }
    if (!still()) {
      if (ph === 'go' && t > next && P.length < 1500) { const age = t - since; S.push({ x: W * (R() < .5 ? .03 + R() * .24 : .73 + R() * .24), y: H, to: H * (.12 + R() * .4), v: H * (.9 + R() * .4) }); next = t + (age < 14000 ? 120 : age < 60000 ? 380 : 1500) * (.6 + R() * .8); }
      S = S.filter((r) => { r.y -= r.v * dt; r.v *= 1 - dt * .5; g.globalAlpha = .9; g.strokeStyle = '#FFE9A8'; g.lineWidth = 2.5; g.beginPath(); g.moveTo(r.x, r.y + 26); g.lineTo(r.x, r.y); g.stroke(); if (r.y < r.to) { burst(r.x, r.y); return false; } return true; });
      rings = rings.filter((r) => { r.r += r.v * dt; r.l -= dt * 1.1; if (r.l <= 0) return false; g.globalAlpha = r.l * .5; g.strokeStyle = r.col; g.lineWidth = 2 + r.l * 8; g.beginPath(); g.arc(r.x, r.y, r.r, 0, 7); g.stroke(); return true; });
      P = P.filter((p) => { p.l -= dt * p.d; const f = 1 - dt * p.f; p.vx *= f; p.vy = p.vy * f + p.gr * dt; p.x += p.vx * dt; p.y += p.vy * dt; if (p.l <= 0) return false; g.globalAlpha = Math.min(1, p.l * 1.6) * (p.tw && R() < .5 ? .2 : 1); g.strokeStyle = p.col; g.lineWidth = p.w * (.4 + p.l * .8); g.beginPath(); g.moveTo(p.x - p.vx * .1, p.y - p.vy * .1); g.lineTo(p.x, p.y); g.stroke(); return true; });
      g.globalCompositeOperation = 'source-over';
      K = K.filter((k) => { k.l -= dt; k.vy += (90 - k.vy) * dt * 1.4; k.vx += Math.sin(t / 500 + k.a) * 30 * dt; k.x += k.vx * dt; k.y += k.vy * dt; k.a += k.va * dt; if (k.y > H + 30 && k.vy > 0 || k.l <= 0) return false; g.globalAlpha = .95; g.fillStyle = k.col; g.save(); g.translate(k.x, k.y); g.rotate(k.a); g.scale(1, Math.cos(k.a * 1.7)); g.fillRect(-k.s / 2, -k.s / 3, k.s, k.s * .66); g.restore(); return true; });
    }
    g.globalAlpha = 1;
  }
  const loop = (t) => { id = requestAnimationFrame(loop); draw(t); };
  const pop = (e, f, d) => { if (!still()) e.animate(f, { duration: d, easing: 'cubic-bezier(.16,1,.3,1)' }); };
  hint.onclick = () => {}; // แตะที่ไหนก็นับ ตัวหน้าทีวีฟังเอง
  return {
    el, hint(v) { hint.hidden = !v; },
    show(phase, { at, song, mine, tryout, u }) {
      if (phase !== ph) {
        const was = ph; ph = phase; el.hidden = !phase; live.cover = !!phase; document.body.classList.toggle('eve', !!phase); el.dataset.p = phase; shown = '';
        if (!phase) { cancelAnimationFrame(id); removeEventListener('resize', size); P = []; S = []; K = []; rings = []; return; }
        if (!was) { size(); addEventListener('resize', size); last = performance.now(); id = requestAnimationFrame(loop); if (!still()) el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 900 }); }
        if (phase === 'go') { since = performance.now(); next = 0; if (!still()) { el.children[1].animate([{ opacity: 1 }, { opacity: 0 }], { duration: 1400, easing: 'ease-out' }); for (let i = 0; i < 6; i++) burst(W * (.1 + i * .16), H * (.18 + R() * .3)); paper(170, true); paper(90, false); } }
      }
      if (!phase) return; const l = at - now(), s = Math.max(0, Math.ceil(l / 1000)), y = new Date(at).getFullYear() + (tryout ? (new Date(at).getMonth() === 11 ? 544 : 543) : 543); frac = l < 60000 ? (phase === 'ten' ? l / 10000 : l / 60000) : 0; stopB.hidden = !tryout;
      const a = phase === 'go' ? 'สวัสดีปีใหม่' : phase === 'ten' ? 'นับพร้อมกัน' : (l > 600000 ? 'นับถอยหลังสู่ปี ' : 'อีกไม่นาน จะถึงปี ') + y, v = phase === 'go' ? String(y) : s <= 60 ? String(s) : [Math.floor(s / 3600) % 24, Math.floor(s / 60) % 60, s % 60].map(two).join(':'), d = Math.floor(s / 86400), b = phase === 'go' ? 'ขอให้เป็นปีที่ดีของทุกคน' : phase === 'ten' ? '' : (tryout ? 'กำลังซ้อม ' : d ? `อีก ${d} วัน ` : '') + (l < 15500 ? 'เพลงเที่ยงคืนพร้อมแล้ว' : 'เตรียมแก้ว เตรียมเสียง แล้วมารวมกันหน้าจอ');
      if (head.textContent !== a) { head.textContent = a; pop(head, [{ opacity: 0, transform: 'translateY(40px)' }, { opacity: 1, transform: 'none' }], 1100); } if (sub.textContent !== b) sub.textContent = b;
      num.classList.toggle('long', v.length > 4);
      if (v !== shown) {
        shown = v; num.textContent = v; num.dataset.t = v;
        if (phase === 'ten') { pop(num, [{ opacity: 0, transform: 'scale(2.6)', filter: 'blur(14px)' }, { opacity: 1, transform: 'scale(1)', filter: 'none', offset: .55 }, { transform: 'scale(.97)' }], 620); el.style.setProperty('--h', String((10 - s) * 34)); rings.push({ x: W / 2, y: H / 2, r: Math.min(W, H) * .2, v: Math.max(W, H) * .8, l: 1, col: pickC() }); if (!still()) for (let i = 0; i < 90; i++) spark(W / 2, H / 2, R() * 6.283, Math.min(W, H) * (.7 + R() * .9), pickC(), { d: 1.1 }); }
        else if (phase === 'go') pop(num, [{ opacity: 0, transform: 'scale(.3) rotate(-6deg)' }, { opacity: 1, transform: 'scale(1.08)', offset: .5 }, { transform: 'none' }], 1300);
        else if (s <= 60) pop(num, [{ transform: 'scale(1.12)' }, { transform: 'none' }], 500);
      }
      const n = song ? (mine ? 'เพลงเที่ยงคืน ' : 'กำลังเล่น ') + song.title + (song.channel ? ' · ' + song.channel : '') : ''; if (tag.textContent !== n) tag.textContent = n;
      code.hidden = phase !== 'wait' || l < 15000; if (u !== url) { url = u; code.firstChild.replaceChildren(qr(u)); }
    }
  };
}

// เสียงติ๊กสิบวินาทีสุดท้าย สร้างเองในเครื่อง ไม่ใช้ไฟล์
let ac = null;
export const warmSound = () => { try { ac ||= new AudioContext(); ac.resume(); } catch {} };
export function tick(n, vol) {
  if (!ac || ac.state !== 'running') return; const t = ac.currentTime, o = ac.createOscillator(), e = ac.createGain(); o.type = 'triangle'; o.frequency.setValueAtTime(n <= 3 ? 1175 : 784, t); o.frequency.exponentialRampToValueAtTime(n <= 3 ? 880 : 587, t + .12);
  e.gain.setValueAtTime(.0001, t); e.gain.exponentialRampToValueAtTime(Math.max(.001, .5 * vol / 100), t + .008); e.gain.exponentialRampToValueAtTime(.0001, t + .32); o.connect(e).connect(ac.destination); o.start(t); o.stop(t + .35);
}
