# หน้าต่างเดียว: YouTube ซ้าย คิวขวา ใช้หน้าจำลอง และ (ถ้าสั่ง real) YouTube จริงแบบไม่ล็อกอิน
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
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=55);print('SHOT',n,base64.b64encode(o.getvalue()).decode(),flush=True)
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
                if f and f.query_selector('#app.dock:not([hidden])'): return f
            except Exception: pass
            y.wait_for_timeout(200)
    G="()=>{const r=s=>{const e=document.querySelector(s);if(!e)return null;const b=e.getBoundingClientRect();return [Math.round(b.left),Math.round(b.right),Math.round(b.width)]};return {w:innerWidth,app:r('ytd-app'),head:r('#masthead-container'),dock:r('#kqdock'),player:r('#movie_player'),side:r('ytd-watch-flexy #secondary'),cls:document.documentElement.classList.contains('kqdock'),u:location.pathname}}"
    over=lambda f:f.evaluate("[...document.querySelectorAll('button,.btn,input,h2,b')].filter(e=>e.offsetParent&&(r=>r.width&&(r.right>innerWidth+1||r.left<-1))(e.getBoundingClientRect())).filter(e=>!e.closest('.rail,.pane')).map(e=>e.outerHTML.slice(0,90))")
    if REAL:
        y.goto('https://www.youtube.com/?kq=1',wait_until='domcontentloaded');f=frame();ok('แถบคิวต่อโปรแกรมได้ในหน้า YouTube จริง',bool(f));print(y.evaluate(G),errs[:3]);shot(y,'home')
        y.goto('https://www.youtube.com/results?search_query=karaoke',wait_until='domcontentloaded');f=frame();y.wait_for_timeout(6000);g=y.evaluate(G);print(g);ok('เปลี่ยนหน้าแล้วแถบยังอยู่ และไม่ทับ YouTube',bool(f) and g['head'][1]<=g['dock'][0] and g['app'][1]<=g['dock'][0])
        y.mouse.move(500,400);y.mouse.wheel(0,700);y.wait_for_timeout(2500)
        for k in range(6):
            p=y.evaluate("k=>{const b=[...document.querySelectorAll('a>.kqadd')].map(b=>[b.getBoundingClientRect(),b.dataset.v]).filter(([r])=>r.width&&r.top>70&&r.top<innerHeight-40)[k];return b&&[b[0].left+18,b[0].top+18,b[1]]}",k)
            if not p: break
            y.mouse.click(p[0],p[1]);y.wait_for_timeout(1600);print('say',p[2],y.evaluate("document.querySelector('#kqsay')?.textContent"))
            if len(Q())>=2: break
        q=Q();print(q);ok('กด + แล้วขึ้นในแถบขวา',len(q)>0 and f.inner_text('#title')!='ยังไม่มีเพลงเล่นอยู่');y.wait_for_timeout(3500);shot(y,'search')
        y.mouse.wheel(0,-3000);y.wait_for_timeout(500);t=y.locator('ytd-video-renderer a#video-title').first;t.click();y.wait_for_timeout(7000);g=y.evaluate(G);print(g);ok('เปิดคลิปในหน้าต่างเดิม แถบยังอยู่ ตัวเล่นไม่โดนทับ',g['u']=='/watch' and g['cls'] and g['player'][1]<=g['dock'][0]+1 and g['side'][1]<=g['dock'][0]+1 and frame(5) is not None);shot(y,'watch')
        f=frame(5);f.click('#dtop .btn:last-child');y.wait_for_timeout(1500);g=y.evaluate(G);print(g);ok('ซ่อนคิวแล้ว YouTube เต็มจอ',not g['cls'] and g['app'][1]>1400)
        y.click('#kqtab');y.wait_for_timeout(800);ok('แสดงคิวกลับ',y.evaluate(G)['cls'])
        # กดลงชื่อเข้าใช้ ไปหน้า Google ในหน้าต่างเดิม แล้วกลับมา แถบต้องยังอยู่ (ไม่ล็อกอินจริง)
        y.goto('https://www.youtube.com/',wait_until='domcontentloaded');y.wait_for_timeout(4000);n=len(c.pages);y.locator('ytd-masthead a[href*="accounts.google.com"]').first.click();y.wait_for_timeout(6000);w=re.sub(r'[?#].*','',y.url);print(w,y.title());ok('ลงชื่อเข้าใช้เปิดในหน้าต่างเดิม','accounts.google.com' in w and len(c.pages)==n)
        y.goto('https://www.youtube.com/',wait_until='domcontentloaded');ok('กลับจากหน้าลงชื่อเข้าใช้แล้วแถบยังอยู่',bool(frame()) and y.evaluate(G)['cls'])
        z=c.new_page();z.goto('https://www.youtube.com/results?search_query=x',wait_until='domcontentloaded');z.wait_for_timeout(2500);ok('แท็บ YouTube ปกติไม่เปลี่ยน',z.locator('#kqdock').count()==0)
    else:
        c.route(re.compile(r'https://www\.youtube\.com/.*'),lambda r:r.fulfill(body=PAGE,content_type='text/html; charset=utf-8'))
        ct.wait_for_timeout(800);ok('ส่วนขยายรุ่นเก่าไม่เปิดหน้าต่างเดียว',SE()['dock'] is False)
        ok('โปรแกรมวางไฟล์รุ่นใหม่ให้แล้ว',json.load(open(X+'/manifest.json'))['version']==new);y.goto('https://www.youtube.com/?kq=1')
        for _ in range(60):
            if SE()['dock']: break
            ct.wait_for_timeout(200)
        f=frame(80);print([w.url for w in c.service_workers],SE()['dock'],y.evaluate(G),[x.url for x in y.frames]);ok('ส่วนขยายโหลดตัวเองใหม่แล้วแถบกลับมา',bool(f) and SE()['dock'] is True);y.wait_for_timeout(700)
        g=y.evaluate(G);ok(f'YouTube ซ้าย คิวขวา ไม่ทับกัน {g}',g['dock']==[1080,1440,360] and g['app'][1]==1080 and g['head'][1]==1080)
        for i in('#a0','#a1'): r=y.locator(i).bounding_box();y.mouse.click(r['x']+26,r['y']+26);y.wait_for_timeout(700)
        ok('กด + แล้วขึ้นในแถบขวา','คืนนี้' in f.inner_text('#title') and 'ทะเล' in f.inner_text('.queue') and Q()==['demoSong000','demoSong001'])
        ok('ลำดับในแถบตรงตามแบบ',f.evaluate("['#dtop','#me','#line','#keys','#right','#q'].map(s=>document.querySelector(s).getBoundingClientRect().top).every((t,i,a)=>!i||t>a[i-1])"));ok('แถบไม่ล้น '+str(over(f)[:2]),not over(f))
        f.click('#keys .go');y.wait_for_timeout(500);ok('ปุ่มหยุดในแถบ',not ST()['playing']);f.click('#keys .go');y.wait_for_timeout(300);shot(y,'mock')
        for k in('find','set','q'): f.click(f'[data-k={k}]');y.wait_for_timeout(700);ok(f'หน้า {k} ในแถบไม่ล้น '+str(over(f)[:2]),not over(f))
        for _ in range(60):
            if f.is_visible('#warn'): break
            y.wait_for_timeout(200)
        ok('คำเตือนจอทีวีไม่ทับปุ่ม',f.is_visible('#warn') and f.evaluate("document.querySelector('#warn').getBoundingClientRect().top>=document.querySelector('#dtop').getBoundingClientRect().bottom&&document.querySelector('#warn').getBoundingClientRect().bottom<=document.querySelector('#bar').getBoundingClientRect().top"));shot(y,'warn')
        f.click('#dtop .btn:last-child');y.wait_for_timeout(400);g=y.evaluate(G);ok('ซ่อนคิว',not g['cls'] and g['app'][1]>1400 and y.is_visible('#kqtab'));y.reload();y.wait_for_timeout(1200);ok('รีเฟรชแล้วยังจำว่าซ่อน',y.is_visible('#kqtab'));y.click('#kqtab');y.wait_for_timeout(500);ok('แสดงกลับ',y.evaluate(G)['cls'])
        y.set_viewport_size({'width':1000,'height':640});y.wait_for_timeout(600);f=frame();ok('จอเล็กไม่ล้น '+str(over(f)[:2]),y.evaluate(G)['dock'][2]==320 and not over(f));shot(y,'small')
        z=c.new_page();z.goto('https://www.youtube.com/results');z.wait_for_timeout(900);ok('แท็บ YouTube ปกติไม่เปลี่ยน',z.locator('#kqdock').count()==0 and z.locator('#a0>.kqadd').count()==1)
        h=subprocess.run(['curl','-sI','-X','GET','--noproxy','localhost','http://localhost:8080/control?dock=1'],capture_output=True,text=True).stdout;ok('หน้าควบคุมปกติยังฝังไม่ได้','X-Frame-Options' in h)
        ok('ไม่มี error '+str(errs[:3]),not errs)
    c.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
