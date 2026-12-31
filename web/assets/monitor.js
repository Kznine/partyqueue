// ช่องดูจอทีวีในหน้าควบคุม: วาดหน้าทีวีชุดเดียวกันจากข้อมูลของเครื่องหลัก วิดีโอเป็นภาพนิ่ง จึงไม่มีเสียงซ้อนและไม่กินเน็ตเพิ่ม
import { h, api, live } from '/assets/app.js';

export function monitor() {
  const say = h('p', { class: 'mst', role: 'status' }), box = h('div', { class: 'mbox' }), el = h('div', { class: 'mon' }, box, say); let f = null, on = false, t = 0, W = 1920, H = 1080, odd = 0;
  const fit = () => { if (!f) return; const r = Math.min(box.clientWidth / W, box.clientHeight / H); if (r > 0) Object.assign(f.style, { width: W + 'px', height: H + 'px', transform: `translate(-50%,-50%) scale(${r})` }); };
  new ResizeObserver(fit).observe(box);
  async function look() {
    const s = live.st; let j = null; try { j = await api('/api/tv/look'); } catch {} if (!on) return;
    if (j?.w >= 320 && j?.h >= 240 && (j.w !== W || j.h !== H)) { W = j.w; H = j.h; fit(); }
    const stop = s?.playing && s.now && !s.eve?.arm && ![1, 3].includes(j?.ps); odd = stop ? odd + 1 : 0;
    const [k, x] = !j ? ['bad', 'ต่อเครื่องหลักไม่ได้'] : j.seen < 0 || j.seen > 9000 ? ['bad', 'จอทีวีไม่ตอบ ตรวจว่าหน้าจอทีวียังเปิดอยู่'] : j.hid ? ['bad', 'หน้าจอทีวีถูกย่อหรือถูกหน้าต่างอื่นบัง'] : odd > 2 ? ['bad', 'วิดีโอบนทีวีไม่เล่น กดปุ่มเล่นที่จอทีวีหนึ่งครั้ง'] : s?.net?.kind === 'spare' || s?.net?.kind === 'tune' ? ['ok', 'เน็ตช้า ทีวีเล่นเพลงสำรองอยู่'] : s?.net?.kind === 'slow' ? ['bad', 'เน็ตช้า ทีวีกำลังโหลดเพลงต่อ'] : s?.playing && s.now && j.ps === 3 ? ['', 'ทีวีกำลังโหลดคลิป'] : ['ok', s?.now && !s.playing ? 'จอทีวีหยุดเพลงอยู่' : 'จอทีวีทำงานปกติ']; el.dataset.k = k; if (say.textContent !== x) say.textContent = x;
  }
  return {
    el, run(v) {
      if (v === on) return; on = v; clearInterval(t); f?.remove(); f = null; odd = 0; if (!v) return;
      f = h('iframe', { src: '/tv?watch=1', title: 'ภาพจากจอทีวี', tabindex: '-1' }); box.append(f); fit(); say.textContent = 'กำลังเปิดภาพ'; look(); t = setInterval(look, 2500);
    }
  };
}
