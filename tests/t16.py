# วางเนื้อที่ไม่มีเวลาแล้วเลื่อนเอง แตะท่อนที่กำลังร้องให้ตรง
import subprocess,os,shutil,time,sys,base64,io
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2);L='http://localhost:8080';F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/i_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=60);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox']);errs=[];c=b.new_context(viewport={'width':1440,'height':860},locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'))
    p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+'/control?app=1');p.wait_for_timeout(1200)
    P=lambda u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    LY=lambda:p.evaluate('fetch("/api/lyrics").then(r=>r.json())');ST=lambda:p.evaluate('import("/assets/app.js").then(m=>m.live.st)');pos=lambda:p.evaluate('import("/assets/app.js").then(m=>m.position())')
    B0=['ท่อนที่ %d ของเพลงนี้'%k for k in range(1,25)];TX='[Verse]\n'+'\n'.join(B0[:8])+'\n\n[Chorus]\n'+'\n'.join(B0[8:16])+'\n\n'+'\n'.join(B0[16:])
    G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(ST()['url']+'/');g.wait_for_timeout(900);g.fill('#name','พี่ต้น');g.click('#join .btn.go');g.wait_for_timeout(700)
    GP=lambda u,d:g.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.status)',[u,d])
    P('/api/add',{'vid':'demoSong004'});GP('/api/add',{'vid':'demoSong005'});P('/api/add',{'vid':'demoSong000'});p.wait_for_timeout(2500);p.click('#nav [data-k=ly]');p.wait_for_timeout(700)
    p.fill('#own',TX);p.click('#saveown');p.wait_for_timeout(900);l=LY();ok('วางเนื้อแล้วได้เวลาโดยประมาณทันที',l['est'] and len(l['lines'])==24 and l['lines'][0]['text']==B0[0] and all(a['t']<b_['t'] for a,b_ in zip(l['lines'],l['lines'][1:])))
    ok('หน้าเนื้อร้องบอกวิธี','โดยประมาณ' in p.inner_text('#lys') and p.is_visible('#taps') and p.is_visible('#tmgo') and not p.is_visible('#untap') and not p.is_visible('#offs'));shot(p,'ly')
    t=c.new_page();t.on('pageerror',lambda e:errs.append(str(e)));t.goto(L+'/tv');t.click('#begin');t.wait_for_timeout(1500);P('/api/ctl',{'do':'seek','value':l['lines'][6]['t']+1});t.wait_for_timeout(1800);cur=t.inner_text('.roll [aria-current] span');print(cur);ok('ทีวีเลื่อนเอง',cur in(B0[6],B0[7]));o=t.evaluate("[...document.querySelectorAll('.roll p span')].map(e=>+e.style.opacity).filter(x=>x>.7).length");r=t.evaluate("(b=>[...document.querySelectorAll('.roll p')].filter(e=>{const r=e.getBoundingClientRect();return r.top>=b.top-2&&r.bottom<=b.bottom+2}).length)(document.querySelector('#lines').getBoundingClientRect())");ok(f'เห็นท่อนรอบ ๆ ชัด {o} อยู่ในจอ {r}',o==5 and r>=5);shot(t,'tv')
    p.click(f'#taps .pick:has-text("{B0[10]}")');p.wait_for_timeout(1500);l=LY();ok('เจ้าของงานแตะแล้วเลื่อนตาม',l['taps']==1 and abs(l['lines'][10]['t']-pos())<3.5 and p.is_visible('#untap') and t.inner_text('.roll [aria-current] span')in(B0[10],B0[11]));shot(p,'lytap')
    ok('แขกแตะเพลงคนอื่นไม่ได้',GP('/api/lyrics/tap',{'key':l['key'],'k':3,'pos':10})==403)
    p.click('#untap');p.wait_for_timeout(700);ok('ล้างจุดได้',LY()['taps']==0)
    P('/api/ctl',{'do':'next'});p.wait_for_timeout(1800);p.fill('#own',TX);p.click('#saveown');p.wait_for_timeout(700);g.click('nav button:has-text("เนื้อร้อง")');P('/api/ctl',{'do':'seek','value':60});g.wait_for_timeout(1800);ok('แขกเจ้าของเพลงเห็นวิธี',g.is_visible('#esttip'));shot(g,'phone')
    n=g.evaluate("[...document.querySelectorAll('#roll p')].findIndex(e=>e.hasAttribute('aria-current'))");g.locator('#roll p').nth(n+2).tap();g.wait_for_timeout(1500);l=LY();ok('แขกแตะเพลงตัวเองได้',l['taps']==1 and abs(l['lines'][n+2]['t']-pos())<3.5);shot(g,'phonetap');v=[x['t'] for x in l['lines']]
    P('/api/ctl',{'do':'next'});p.wait_for_timeout(2500);l=LY();print(l['status'],l.get('est'));ok('เพลงที่มีเวลาอยู่แล้วไม่ถูกแตะต้อง',l['status']=='ok' and not l.get('est') and 'error' in P('/api/lyrics/tap',{'key':l['key'],'k':1,'pos':5}) and LY()['lines']==l['lines'] and not g.is_visible('#esttip'))
    o=t.evaluate("[...document.querySelectorAll('.roll p span')].map(e=>+e.style.opacity).filter(x=>x>.7).length");ok('เนื้อที่มีเวลายังเน้นท่อนเดียว',o<=2)
    P('/api/add',{'vid':'demoSong005'});P('/api/ctl',{'do':'next'});p.wait_for_timeout(2200);l=LY();ok('เล่นอีกครั้งจำจุดที่แตะได้',l['taps']==1 and l['lines'][n+2]['t']==v[n+2]);ok('มือถือไม่ล้น',g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
