// หน้านาฬิกาบนจอทีวี: เวลาจริงตัวใหญ่ คลื่นเสียง เพลงที่เล่น และคิว วิดีโอย่ออยู่มุมขวาล่าง ไม่มีอะไรทับ
import { h, still, pic, face, clock, qr, nye, now } from '/assets/app.js';

const two = (v) => String(v).padStart(2, '0'), N = 72;
// bins() คืนเสียงจริงจาก AME2 หรือไมค์ หรือ null ถ้าไม่มี กรณีนั้นวาดคลื่นจำลองที่ขยับเฉพาะตอนเพลงเล่น
export function clockStage({ close, bins, opts }) {
  const cell = () => h('i'), H = [cell(), cell()], M = [cell(), cell()], S = [cell(), cell()], date = h('p', { id: 'ckd' }), time = h('div', { id: 'ckt', class: 'd', role: 'timer', 'aria-live': 'off' }, h('span', {}, H, h('b', {}, ':'), M), h('small', {}, S));
  const cv = h('canvas', { 'aria-hidden': 'true' }), title = h('h1', { class: 'two' }), who = h('div', { id: 'ckw' }), p0 = h('span'), p1 = h('span'), song = h('div', { id: 'cks' }, title, who), wave = h('div', { id: 'ckv' }, p0, cv, p1), code = h('div', { id: 'ckq' }), n = h('span', { class: 'sub' }), list = h('ol'), none = h('p', { class: 'sub' }, 'คิวว่าง สแกนแล้วเพิ่มเพลงได้เลย');
  const el = h('div', { id: 'clock', hidden: true }, h('div', { id: 'ckl' }, h('div', { id: 'cktop' }, date, nye()), time, wave, song), h('div', { id: 'ckr' }, h('div', { id: 'ckh' }, code, h('div', {}, h('h2', {}, 'สแกนเพิ่มเพลง'), h('p', { class: 'sub' }), h('div', { id: 'ckn' }, h('b', {}, 'คิวถัดไป'), n))), none, list), h('div', { id: 'ckb' }, h('button', { class: 'btn', onclick: close }, 'กลับหน้าเพลง'), ' ', h('button', { class: 'btn', onclick: opts }, 'เลือกช่องเสียงให้คลื่น'))); document.body.append(el);
  const g = cv.getContext('2d'), lv = new Float32Array(N); let on = false, id = 0, last = 0, url = '', qk = '', sk = '', pos = 0, dur = 0, live = false, seed = 1, quiet = 0, real = false;
  function level(t) { // ระดับแต่ละแท่ง 0-1 เสียงเบสอยู่กลาง แผ่ออกสองข้าง
    const b = live ? bins() : null; let any = 0; if (b) for (let i = 1; i < 200; i++) any = Math.max(any, b[i]); if (any > 24) quiet = t; real = !!b && t - quiet < 4000; cv.dataset.real = real ? '1' : '';
    return (i) => {
      const d = Math.abs(i - (N - 1) / 2) / (N / 2); if (!live) return 0; if (real) { const k = Math.floor(1 + Math.pow(d, 1.7) * 210); return Math.min(1, Math.pow((b[k] + b[k + 1]) / 510, 1.5) * (1 + d * .9)); }
      const s = t / 1000, beat = Math.pow(Math.max(0, Math.sin(s * 6.283 * (.95 + seed * .25))), 6), w = .5 + .5 * Math.sin(i * .9 + s * 2.1 + seed * 9) * Math.sin(i * .37 - s * 3.3), v = .5 + .5 * Math.sin(i * 2.3 + s * 5.2 + seed * 5); return Math.min(1, (.2 + .75 * w * v + .42 * beat * (1 - d)) * (1 - d * .5));
    };
  }
  function draw(t) {
    const W = cv.clientWidth, Hh = cv.clientHeight, z = Math.min(2, devicePixelRatio || 1); if (!W) return; if (cv.width !== Math.round(W * z)) { cv.width = Math.round(W * z); cv.height = Math.round(Hh * z); } g.setTransform(z, 0, 0, z, 0, 0); g.clearRect(0, 0, W, Hh);
    const dt = Math.min(.1, (t - last) / 1000), f = level(t), step = W / N, w = step * .56, q = g.createLinearGradient(0, 0, W, 0); last = t; q.addColorStop(0, '#FF5C8A'); q.addColorStop(.5, '#FFD166'); q.addColorStop(1, '#8E7BFF'); const cut = dur ? pos / dur * W : 0;
    for (let i = 0; i < N; i++) { const v = still() ? (live ? .35 : 0) : f(i); lv[i] += (v - lv[i]) * Math.min(1, dt * (v > lv[i] ? 22 : 7)); const y = Math.max(w, lv[i] * Hh), x = i * step + (step - w) / 2; g.globalAlpha = x < cut ? 1 : .38; g.fillStyle = q; g.beginPath(); g.roundRect(x, (Hh - y) / 2, w, y, w / 2); g.fill(); } g.globalAlpha = 1;
  }
  const put = (e, v) => { if (e.textContent !== v) e.textContent = v; };
  function tick() { const d = new Date(now()); [...two(d.getHours())].forEach((c, i) => put(H[i], c)); [...two(d.getMinutes())].forEach((c, i) => put(M[i], c)); [...two(d.getSeconds())].forEach((c, i) => put(S[i], c)); put(date, d.toLocaleDateString('th-TH', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })); }
  const loop = (t) => { id = requestAnimationFrame(loop); tick(); draw(t); };
  return {
    el,
    show(v) { if (v === on) return; on = v; el.hidden = !v; cancelAnimationFrame(id); if (v) { quiet = performance.now(); last = performance.now(); tick(); id = requestAnimationFrame(loop); if (!still()) el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 600 }); } },
    play(p, playing) { pos = p; live = playing; put(p0, dur ? clock(p) : ''); },
    draw(st, way) {
      const s = st.now; dur = s?.dur || 0; put(p1, dur ? clock(dur) : ''); wave.classList.toggle('off', !s); if (st.url !== url) { url = st.url; code.replaceChildren(qr(url)); } put(el.querySelector('#ckh .sub'), way);
      const k = [s?.key, s?.title, s?.by].join(); if (k !== sk) { sk = k; seed = [...(s?.vid || 'a')].reduce((a, c) => (a * 31 + c.charCodeAt(0)) % 997, 7) / 997; title.textContent = s ? s.title : 'ใครร้องเพลงแรกดี'; who.replaceChildren(...(s ? [face(s.by, s.byId, 40), s.byId === 'auto' ? 'เล่นอัตโนมัติ' : s.byId === 'nye' ? s.by : `${s.by} กำลังร้อง`, s.channel && h('span', { class: 'sub cut' }, s.channel)].filter(Boolean) : [])); }
      const l = st.queue.slice(0, 6), up = !l.length && s && st.up ? [st.up] : [], c = JSON.stringify([l, up].map((x) => x.map((y) => [y.key, y.vid, y.title, y.by]))); put(n, st.queue.length ? st.queue.length + ' เพลง' : ''); none.hidden = !!(l.length || up.length);
      if (c !== qk) { qk = c; list.replaceChildren(...[...l, ...up].map((x, i) => h('li', {}, pic(x), h('div', {}, h('b', { class: 'cut' }, x.title), h('span', { class: 'sub cut' }, up.length ? 'เล่นต่อเอง' : `${i + 1}. ${x.by || ''}`))))); }
    }
  };
}
