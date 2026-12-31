# แอปเต็มรูปแบบ: เมนูซ้าย YouTube หรือหน้าในแอปตรงกลาง คิวและตั้งค่าขวา ใช้หน้าจำลอง และ (ถ้าสั่ง real) YouTube จริงแบบไม่ล็อกอิน
import subprocess,os,shutil,time,sys,re,base64,io,json
from playwright.sync_api import sync_playwright
REAL='real' in sys.argv
for d in('/tmp/kqd','/tmp/prof','/tmp/inst'): shutil.rmtree(d,ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
if REAL:
    for k in('KQ_API','KQ_OEMBED','KQ_IMG'): E.pop(k)
os.makedirs('/tmp/inst');shutil.copy('/tmp/kq','/tmp/inst/kq');lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2)
F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/g_{n}.png')
    if os.environ.get('SHOW'): # พิมพ์รูปย่อลง log ไว้ดูหน้าตา
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=55);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
I='<img style="width:100%;height:100%;display:block;background:#468">'
PAGE='''<!doctype html><meta charset=utf-8><title>YouTube</title><style>body{margin:0}ytd-app{display:block;height:2000px}#masthead-container{position:fixed;top:0;width:100%;height:56px;background:#eee}.c{display:inline-block;width:300px;height:170px;margin:70px 8px 0}.c>a{display:block;width:300px;height:170px}</style>
<ytd-app><div id=masthead-container></div><div class=c><a id=a0 href="/watch?v=demoSong000">'''+I+'''</a></div><div class=c><a id=a1 href="/watch?v=demoSong001">'''+I+'''</a></div></ytd-app>'''
X='/tmp/inst/PartyQueue-Chrome'
try:
  with sync_playwright() as pw:
    man=json.load(open(X+'/manifest.json'));new=man['version']
    run=lambda:subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg)
    if not REAL: a.terminate();a.wait();json.dump(dict(man,version='1.1.9'),open(X+'/manifest.json','w')) # Chrome เปิดอยู่ก่อนพร้อมส่วนขยายรุ่นเก่า
    os.makedirs('/tmp/prof/Default');json.dump({'extensions':{'ui':{'developer_mode':True}}},open('/tmp/prof/Default/Preferences','w')) # เครื่องจริงต้องเปิดโหมดนี้จึงติดตั้งได้
    c=pw.chromium.launch_persistent_context('/tmp/prof',channel='chromium',headless=True,args=['--no-proxy-server','--no-sandbox','--disable-extensions-except='+X,'--load-extension='+X],viewport={'width':1440,'height':860},locale='th-TH')
    if not c.service_workers: c.wait_for_event('serviceworker')
    if not REAL: c.new_page().wait_for_timeout(1500);a=run();time.sleep(1.2)
    print('Chromium',c.browser.version if c.browser else '',flush=True)
    ct=c.new_page();ct.goto('http://localhost:8080/control');ct.wait_for_timeout(500);ST=lambda:ct.evaluate('import("/assets/app.js").then(m=>m.live.st)');SE=lambda:ct.evaluate('fetch("/api/settings").then(r=>r.json())')
    Q=lambda:[s['vid'] for s in ([ST()['now']] if ST()['now'] else [])+ST()['queue']]
    y=c.new_page();errs=[];y.on('pageerror',lambda e:errs.append(str(e)));y.on('console',lambda e:errs.append(e.text) if e.type=='error' and 'localhost' in e.text else None)
    def frame(t=60):
        for _ in range(t):
            f=next((f for f in y.frames if 'dock=1' in f.url and '/control' in f.url),None)
            try:
                if f and f.query_selector('#app.full:not([hidden])'): return f
            except Exception: pass
            y.wait_for_timeout(200)
    G="()=>{const r=s=>{const e=document.querySelector(s);if(!e)return null;const b=e.getBoundingClientRect();return [Math.round(b.left),Math.round(b.right),Math.round(b.top),Math.round(b.bottom)]};const c=document.documentElement.classList;return {app:r('ytd-app'),head:r('#masthead-container'),player:r('#movie_player'),side:r('ytd-watch-flexy #secondary'),guide:r('ytd-mini-guide-renderer'),on:c.contains('kqdock'),hole:c.contains('kqhole'),top:(e=>e&&(e.id||e.tagName))(document.elementFromPoint(700,400)),u:location.pathname}}"
    H=lambda f:f.evaluate("(r=>[r.left,r.right,r.top,r.bottom].map(Math.round))(document.querySelector('#pages').getBoundingClientRect())")
    inside=lambda g,h,*k:all(g[x] and g[x][0]>=h[0]-1 and g[x][1]<=h[1]+1 for x in k)
    def nav(f,k): f.click(f'#nav [data-k={k}]');y.wait_for_timeout(1000)
    PV="(()=>{const r=s=>{const b=document.querySelector(s).getBoundingClientRect();return [b.left,b.top,b.width,b.height].map(Math.round)};return [r('#pv'),r(document.querySelector('#app').dataset.v==='np'?'#slot2':'#slot')]})()"
    mini=lambda:next(x for x in y.frames if '/tv?mini' in x.url)
    over=lambda f:f.evaluate("[...document.querySelectorAll('button,.btn,input,h2,b')].filter(e=>e.offsetParent&&(r=>r.width&&(r.right>innerWidth+1||r.left<-1))(e.getBoundingClientRect())).filter(e=>!e.closest('.rail,.pane')).map(e=>e.outerHTML.slice(0,90))")
    if REAL:
        y.goto('https://www.youtube.com/?kq=1',wait_until='domcontentloaded');f=frame();ok('แอปเปิดในหน้าต่าง YouTube จริง',bool(f));y.wait_for_timeout(1500);print(y.evaluate(G),errs[:3]);ok('หน้าแรกคลุม YouTube',y.evaluate(G)['top']=='kqdock');shot(y,'home')
        nav(f,'find');y.wait_for_timeout(1500);y.goto('https://www.youtube.com/results?search_query=karaoke',wait_until='domcontentloaded');f=frame();y.wait_for_timeout(5000);v=f.evaluate("document.querySelector('#app').dataset.v");print('view',v)
        if v!='find': nav(f,'find')
        y.wait_for_timeout(1500);g=y.evaluate(G);h=H(f);print(g,h);ok('หน้าค้นหาอยู่ในช่องกลาง ไม่ทับกัน',g['hole'] and inside(g,h,'app','head') and g['top']!='kqdock')
        y.mouse.move(500,400);y.mouse.wheel(0,700);y.wait_for_timeout(2500)
        added=False
        for k in range(6):
            p=y.evaluate("k=>{const b=[...document.querySelectorAll('a>.kqadd')].map(b=>[b.getBoundingClientRect(),b.dataset.v]).filter(([r])=>r.width&&r.top>80&&r.top<innerHeight-160&&(e=>e&&e.closest('.kqadd'))(document.elementFromPoint(r.left+18,r.top+18)))[k];return b&&[b[0].left+18,b[0].top+18,b[1]]}",k)
            if not p: break
            y.mouse.click(p[0],p[1]);y.wait_for_timeout(1600);SAY=y.evaluate("document.querySelector('#kqsay')?.textContent") or '';print('say',p[2],SAY);added=added or SAY.startswith('เพิ่ม')
            if added: break
        q=Q();print(q);ok('กด + แล้วโปรแกรมรับเข้าคิว',added);y.wait_for_timeout(6000);print('mini',mini().evaluate('[window.kqErr,kqOn(),document.querySelector("iframe")?.src?.slice(0,60)]'),ST()['tv'],ct.evaluate('import("/assets/app.js").then(m=>m.live.tick)'));shot(y,'search')
        y.mouse.wheel(0,-3000);y.wait_for_timeout(500);t=y.locator('ytd-video-renderer a#video-title').first;t.click();y.wait_for_timeout(7000);g=y.evaluate(G);h=H(f);print(g,h);ok('เปิดคลิปในช่องกลาง แอปยังอยู่ ตัวเล่นไม่โดนทับ',g['u']=='/watch' and g['on'] and inside(g,h,'player','side'));shot(y,'watch')
        nav(f,'home');ok('ออกจากหน้าค้นหาแล้วคลิป YouTube หยุด',y.evaluate("document.querySelector('#movie_player video')?.paused!==false"));shot(y,'home2')
        nav(f,'find');print('hist');y.goto('https://www.youtube.com/',wait_until='domcontentloaded');f=frame();y.wait_for_timeout(4000);n=len(c.pages);y.locator('ytd-masthead a[href*="accounts.google.com"]').first.click();y.wait_for_timeout(6000);w=re.sub(r'[?#].*','',y.url);print(w,y.title());ok('ลงชื่อเข้าใช้เปิดในหน้าต่างเดิม','accounts.google.com' in w and len(c.pages)==n)
        y.goto('https://www.youtube.com/',wait_until='domcontentloaded');ok('กลับจากหน้าลงชื่อเข้าใช้แล้วแอปยังอยู่',bool(frame()) and y.evaluate(G)['on'])
        # ตัวเล่นฝังของจริง: เทียบหน้าทีวีปกติกับตัวเล่นในแอป เครื่องทดสอบบนคลาวด์มักโดน YouTube ขอยืนยันตัวตน จึงเทียบว่าได้ผลเหมือนกัน
        V='M7lc1UVf-VE';R="async v=>{await new Promise(r=>window.YT?.Player?r():setTimeout(r,3000));const d=document.createElement('div');document.body.append(d);return await new Promise(r=>{const o={};let p=new YT.Player(d,{videoId:v,playerVars:{autoplay:1,mute:1,origin:location.origin},events:{onError:e=>o.err=e.data,onStateChange:e=>(o.s??=[]).push(e.data)}});setTimeout(()=>r(o),9000)})}"
        t=c.new_page();t.goto('http://localhost:8080/tv');t.wait_for_timeout(1500);e1=t.evaluate(R,V);t.close();f=frame();y.wait_for_timeout(1500);e2=mini().evaluate(R,V);print('embed tv',e1,'app',e2);ok('ตัวเล่นในแอปได้ผลเหมือนหน้าทีวี',e1==e2 or (1 in e2.get('s',[])))
        z=c.new_page();z.goto('https://www.youtube.com/results?search_query=x',wait_until='domcontentloaded');z.wait_for_timeout(2500);ok('แท็บ YouTube ปกติไม่เปลี่ยน',z.locator('#kqdock').count()==0)
    else:
        c.route(re.compile(r'https://www\.youtube\.com/.*'),lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript') if 'iframe_api' in r.request.url else r.fulfill(body=PAGE,content_type='text/html; charset=utf-8'))
        ct.wait_for_timeout(800);ok('ส่วนขยายรุ่นเก่าไม่เปิดหน้าต่างเดียว',SE()['dock'] is False)
        ok('โปรแกรมวางไฟล์รุ่นใหม่ให้แล้ว',json.load(open(X+'/manifest.json'))['version']==new);y.goto('https://www.youtube.com/?kq=1')
        for _ in range(60):
            if SE()['dock']: break
            ct.wait_for_timeout(200)
        y.wait_for_timeout(3000) # หน้าต่างรีเฟรชตัวเองหลังส่วนขยายโหลดใหม่
        f=frame(80);print([w.url for w in c.service_workers],SE()['dock'],y.evaluate(G),[x.url for x in y.frames]);ok('ส่วนขยายโหลดตัวเองใหม่แล้วแอปกลับมา',bool(f) and SE()['dock'] is True);y.wait_for_timeout(900)
        g=y.evaluate(G);ok(f'หน้าแรกคลุมทั้งหน้าต่าง {g}',g['top']=='kqdock' and not g['hole']);shot(y,'empty')
        f.click('#qtabs [data-t=s]');y.wait_for_timeout(300)
        with y.expect_request('**/api/open') as rq: f.click('#qset .btn:has-text("หน้าควบคุมแยก")')
        ok('เปิดหน้าควบคุมแบบเดิมแยกหน้าต่างได้','panel' in rq.value.post_data and rq.value.response().ok);f.click('#qtabs [data-t=q]')
        nav(f,'find');g=y.evaluate(G);h=H(f);ok(f'หน้าค้นหาเห็น YouTube ในช่องกลาง {g} {h}',g['hole'] and g['top']!='kqdock' and inside(g,h,'app','head') and g['head'][2]==h[2])
        for i in('#a0','#a1'): r=y.locator(i).bounding_box();y.mouse.click(r['x']+26,r['y']+26);y.wait_for_timeout(900)
        ok('กด + แล้วขึ้นในคิวพร้อมชื่อคนเพิ่ม','คืนนี้' in f.inner_text('#title') and 'ทะเล' in f.inner_text('#q .queue') and 'เพิ่ม' in f.inner_text('#q .queue') and Q()==['demoSong000','demoSong001'])
        y.wait_for_timeout(1500);ok('เพลงแรกเล่นในแอปเอง',mini().evaluate('kqOn()&&__p.s')==1 and ST()['tv'].startswith('mini-'));a1,b1=f.evaluate(PV);ok(f'วิดีโออยู่ในช่อง {a1} {b1}',a1==b1 and a1[2]>=300);ok('ไม่ล้น '+str(over(f)[:3]),not over(f));shot(y,'find')
        ok('หน้า YouTube กดได้ในช่อง',y.evaluate("(r=>document.elementFromPoint(r.left+150,r.top+120)?.tagName)(document.querySelector('#a1').getBoundingClientRect())")=='IMG')
        y.evaluate('scrollTo(0,500)');y.wait_for_timeout(200);HIT=lambda b:y.evaluate("([x,y])=>document.elementFromPoint(x,y)?.id",[b['x']+b['width']/2,b['y']+b['height']/2]) # iframe เริ่มที่มุมจอ พิกัดจึงตรงกัน
        f.click('#q .queue [aria-label^="ใส่เพลย์ลิสต์"]');y.wait_for_timeout(700);r=f.locator('#pickl .pick').first.bounding_box();shot(y,'pick');ok('เลือกเพลย์ลิสต์จากคิวแล้ว YouTube ไม่บัง',HIT(r)=='kqdock' and not y.evaluate(G)['hole'])
        y.mouse.click(r['x']+r['width']/2,r['y']+r['height']/2);y.wait_for_timeout(600);r=f.locator('#askv').bounding_box();ok('ช่องตั้งชื่อก็ไม่โดนบัง',HIT(r)=='kqdock');y.mouse.click(r['x']+20,r['y']+10);y.keyboard.type('จากคิว');r=f.locator('#ask .btn.go').bounding_box();y.mouse.click(r['x']+r['width']/2,r['y']+r['height']/2);y.wait_for_timeout(700)
        r=f.locator('#toasts div').last.bounding_box();g=y.evaluate(G);h=H(f);print(r,h,y.evaluate('scrollY'));ok('ใส่เพลย์ลิสต์แล้ว YouTube กลับมาที่เดิม เห็นข้อความยืนยัน',g['hole'] and g['top']!='kqdock' and r['x']>=h[1] and y.evaluate('scrollY')==500 and 'จากคิว' in [z['name'] for z in ct.evaluate('fetch("/api/sets").then(r=>r.json())')['sets']]);shot(y,'picked');y.evaluate('scrollTo(0,0)')
        f.click('#wide');y.wait_for_timeout(900);g=y.evaluate(G);h=H(f);ok('ขยายแล้วเห็นคิวกับตั้งค่าพร้อมกัน',f.is_visible('#qset .sw') and f.is_visible('#q .queue') and inside(g,h,'app','head') and not over(f));shot(y,'wide');f.click('#wide');y.wait_for_timeout(700)
        f.click('#qtabs [data-t=s]');y.wait_for_timeout(300);ok('แท็บตั้งค่าอยู่ข้างคิว',f.is_visible('#qset .sw') and not f.is_visible('#q .queue'));w=ST()['lockAdd'];f.click('#qset .sw:nth-child(5)');y.wait_for_timeout(400);ok('สวิตช์ในแผงขวาใช้ได้',ST()['lockAdd']!=w);f.click('#qset .sw:nth-child(5)');shot(y,'qset');f.click('#qtabs [data-t=q]')
        f.click('#like');y.wait_for_timeout(700);nav(f,'home');ok('กดชอบแล้วขึ้นหน้าแรกและเมนู','เพลงที่ชอบ' in f.inner_text('#v-home') and 'เพลงที่ชอบ' in f.inner_text('#pls'));shot(y,'home')
        nav(f,'np');y.wait_for_timeout(1500);a1,b1=f.evaluate(PV);ok(f'หน้ากำลังเล่น วิดีโอใหญ่และเนื้อร้องวิ่ง {a1} {b1}',a1==b1 and a1[2]>380 and f.locator('#npl [aria-current]').count()==1);ok('ย้ายช่องแล้วเพลงไม่สะดุด',mini().evaluate('__p.s')==1 and mini().evaluate('__log.length')==1);shot(y,'np')
        f.click('#npt .btn:nth-child(2)');f.click('#pickl .pick');f.fill('#ask input','ร้องคืนนี้');f.click('#ask .btn.go');y.wait_for_timeout(900);nav(f,'sets');ok('สร้างเพลย์ลิสต์จากเพลงที่เล่น','ร้องคืนนี้' in f.inner_text('#sets'));shot(y,'sets')
        f.click('#q .queue [aria-label^="ใส่เพลย์ลิสต์"]');f.click('#pickl .pick:has-text("ร้องคืนนี้")');y.wait_for_timeout(900);f.click('#pls button:has-text("ร้องคืนนี้")');y.wait_for_timeout(700);ok('เพิ่มเพลงจากคิวเข้าเพลย์ลิสต์',f.locator('#v-list .hit').count()==2);shot(y,'list')
        f.click('#v-list .hit:nth-child(2) [aria-label^="เล่น"]');y.wait_for_timeout(1500);w=f.locator('#v-list .hit').all_inner_texts();ok('เล่นจากเพลย์ลิสต์ทันที',ST()['now']['title'][:6] in w[1] and len(ST()['queue'])==1 and mini().evaluate('__p.s')==1)
        f.click('#v-list .hit:nth-child(1) [aria-label^="เอาออก"]');y.wait_for_timeout(700);ok('เอาเพลงออกจากเพลย์ลิสต์',f.locator('#v-list .hit').count()==1)
        for k in('hist','ly','ppl','set'): nav(f,k);ok(f'หน้า {k} ไม่ล้น '+str(over(f)[:2]),not over(f));shot(y,k)
        ok('หน้าปาร์ตี้มีคิวอาร์',f.locator('#pqr svg').count()==1)
        f.click('#keys .go');y.wait_for_timeout(500);ok('หยุดได้',not ST()['playing'] and mini().evaluate('__p.s')==2);f.click('#keys .go');y.wait_for_timeout(500);ok('เล่นต่อได้',mini().evaluate('__p.s')==1)
        tv=c.new_page();tv.goto('http://localhost:8080/tv');tv.click('#begin');tv.wait_for_timeout(4500);ok('เปิดจอทีวีแล้วเสียงย้ายไปทีวี',tv.evaluate('__p.s')==1 and mini().evaluate('__p.s')!=1 and not mini().evaluate('kqOn()'));y.wait_for_timeout(900);y.bring_to_front();y.wait_for_timeout(3500);mw=[x for x in y.frames if 'watch=1' in x.url];print(f.inner_text('#pvo'));ok('แอปแสดงภาพจากจอทีวี ในหน้าต่างที่มี YouTube',len(mw)==1 and mw[0].inner_text('#title')==tv.inner_text('#title')!='' and 'จอทีวี' in f.inner_text('#pvo .mst'));shot(y,'ontv')
        f.click('#pvo .btn');y.wait_for_timeout(2500);ok('กดเล่นที่นี่แล้วเสียงกลับมา',mini().evaluate('__p.s')==1 and tv.evaluate('__p.s')!=1);print(mini().evaluate('[kqOn(),__p.s]'),tv.evaluate('__p.s'),ST()['tv']);tv.close()
        nav(f,'find');T='import("/assets/app.js").then(m=>m.live.tick.pos)';w=ct.evaluate(T);y.reload();f=frame(80);y.wait_for_timeout(2500);ok('โหลดหน้าใหม่แล้วอยู่หน้าเดิม เพลงเล่นต่อที่เดิม',f.get_attribute('#app','data-v')=='find' and mini().evaluate('kqOn()&&__p.s')==1 and ct.evaluate(T)>w)
        y.set_viewport_size({'width':1100,'height':660});y.wait_for_timeout(900);nav(f,'find');ok('จอเล็กไม่ล้น '+str(over(f)[:3]),not over(f) and inside(y.evaluate(G),H(f),'app','head'));shot(y,'small')
        z=c.new_page();z.goto('https://www.youtube.com/results');z.wait_for_timeout(900);ok('แท็บ YouTube ปกติไม่เปลี่ยน',z.locator('#kqdock').count()==0 and z.locator('#a0>.kqadd').count()==1)
        with ct.expect_request('**/api/open') as rq: ct.click('#toapp')
        ok('ปุ่ม YouTube ในแอปจากหน้าควบคุมเดิม','control' in rq.value.post_data and rq.value.response().ok)
        o=c.new_page();o.set_viewport_size({'width':360,'height':800});o.goto('http://localhost:8080/control?panel=1&dock=1');o.wait_for_selector('#stale .btn',timeout=12000);ok('ส่วนขยายค้างรุ่นเก่ามีวิธีแก้บอก','PartyQueue-Chrome' in o.inner_text('#stale'));shot(o,'stale');o.close()
        for u in('control?dock=1','tv'): h=subprocess.run(['curl','-sI','-X','GET','--noproxy','localhost','http://localhost:8080/'+u],capture_output=True,text=True).stdout;ok('หน้าอื่นยังฝังไม่ได้ '+u,'X-Frame-Options' in h)
        e0=list(errs);y.set_viewport_size({'width':1440,'height':860});a.terminate();a.wait();y.wait_for_timeout(6500);g=y.evaluate(G);ok(f'ปิดโปรแกรมแล้วยังใช้ YouTube ได้ {g}',g['top']!='kqdock' and g['app'][1]==1060);y.reload();y.wait_for_timeout(7000);g=y.evaluate(G);ok(f'เปิดค้างตอนโปรแกรมปิด หน้าต่างยังกดได้ {g}',g['top']!='kqdock' and g['app'][1]==1060);shot(y,'off');errs=e0
        ok('ไม่มี error '+str(errs[:3]),not errs)
    c.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
