# ปุ่ม + บนรูปคลิป: หน้า YouTube จำลอง และ (ถ้าสั่ง real) หน้า YouTube จริงแบบไม่ล็อกอิน
import subprocess,os,shutil,time,sys,re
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
I='<img style="width:100%;height:100%;display:block;background:#468">'
PAGE='''<!doctype html><meta charset=utf-8><title>YouTube</title><style>body{margin:0;padding:70px 20px;height:3000px}a{display:block}.c{display:inline-block;width:300px;height:170px;margin:8px}.c>a{width:300px;height:170px}#pv{position:absolute;z-index:50;background:#a33;display:none}</style>
<div id=movie_player><a id=end href="/watch?v=demoSong009">'''+I+'''</a></div>
<div class=c><a id=a0 href="/watch?v=demoSong000&t=5">'''+I+'''</a><a id=title href="/watch?v=demoSong000">ชื่อเพลง</a></div><span><a id=ico style="display:inline-block;height:20px" href="/watch?v=demoSong003"><img width=14 height=14>ลิงก์ในคำอธิบาย</a></span>
<yt-lockup-view-model class=c><a id=a1 href="/watch?v=demoSong001&list=RDx"><yt-thumbnail-view-model>'''+I+'''</yt-thumbnail-view-model></a></yt-lockup-view-model>
<div class=c><a id=a2 href="/shorts/demoSong002">'''+I+'''</a></div><div id=more></div><div id=pv></div>
<script>window.nav=0;document.addEventListener('click',e=>{const a=e.target.closest('a');if(a){nav++;e.preventDefault()}if(e.target.id=='pv')nav++},true);
document.querySelectorAll('.c>a').forEach(a=>a.addEventListener('mouseenter',()=>{const r=a.getBoundingClientRect(),p=document.querySelector('#pv');p.style.cssText=`display:block;left:${r.left}px;top:${r.top+scrollY}px;width:${r.width}px;height:${r.height}px`}))</script>'''
try:
  with sync_playwright() as pw:
    ext='/tmp/inst/PartyQueue-Chrome'
    c=pw.chromium.launch_persistent_context('/tmp/prof',channel='chromium',headless=True,args=['--no-proxy-server','--no-sandbox','--disable-extensions-except='+ext,'--load-extension='+ext],viewport={'width':1360,'height':860},locale='th-TH')
    ct=c.new_page();ct.goto('http://localhost:8080/control');ct.wait_for_timeout(500);ST=lambda:ct.evaluate('import("/assets/app.js").then(m=>m.live.st)')
    Q=lambda:[s['vid'] for s in ([ST()['now']] if ST()['now'] else [])+ST()['queue']]
    y=c.new_page()
    if REAL:
        for name,u in(('ค้นหา','https://www.youtube.com/results?search_query=karaoke'),('หน้าดูคลิป','https://www.youtube.com/watch?v=jNQXAC9IVRw')):
            y.goto(u,wait_until='domcontentloaded');y.wait_for_timeout(9000);y.screenshot(path=f'/tmp/r_{u[24]}.png')
            r=y.evaluate("""()=>{const v=e=>{const r=e.getBoundingClientRect();return r.width>0&&r.bottom>0&&r.top<innerHeight};const t=[...document.querySelectorAll('a[href*="/watch?"],a[href*="/shorts/"]')].filter(a=>a.querySelector('img')&&v(a)&&a.offsetHeight>=50&&!a.closest('#movie_player'));const g=t.filter(a=>{const b=a.querySelector(':scope>.kqadd');if(!b)return false;const r=b.getBoundingClientRect(),i=a.getBoundingClientRect();return r.width===36&&Math.abs(r.left-i.left-8)<3&&Math.abs(r.top-i.top-8)<3});return [document.title,location.pathname,t.length,g.length,document.querySelectorAll('#movie_player .kqadd').length,[...new Set(t.map(a=>a.parentElement.tagName+'>'+a.className.slice(0,50)))].slice(0,6)]}""");print(name,r)
            ok('หน้าจริง '+name+' มีปุ่มครบทุกรูปที่เห็น',r[2]>0 and r[2]==r[3] and r[4]==0)
            for k in range(5 if r[2] else 0): # บางคลิปเจ้าของไม่ให้เล่นข้างนอก ลองตัวถัดไป
                # เลือกปุ่มที่อยู่กลางจอ ชี้ค้างให้ตัวอย่างเล่นก่อน แล้วกด
                p=y.evaluate("k=>{const b=[...document.querySelectorAll('a>.kqadd')].map(b=>[b.parentElement.getBoundingClientRect(),b.dataset.v])  .filter(([r])=>r.top>90&&r.top+40<innerHeight&&r.width>90)[k];return b&&[b[0].left,b[0].top,b[0].width,b[0].height,b[1]]}",k)
                if not p: break
                if p:
                    u0=y.url;y.mouse.move(p[0]+p[2]*.6,p[1]+p[3]*.6);y.wait_for_timeout(2500);y.screenshot(path=f'/tmp/r_{u[24]}_hover.png');y.mouse.move(p[0]+26,p[1]+26,steps=8);y.wait_for_timeout(300);y.mouse.click(p[0]+26,p[1]+26);y.wait_for_timeout(2500);print(p[4],Q(),y.url==u0,y.evaluate("document.querySelector('#kqsay')?.textContent"));done=p[4] in Q() and y.url==u0
                if done: break
            if r[2]: ok('หน้าจริง กดแล้วเข้าคิว ไม่เปิดคลิป',done)
    else:
        errs=[];y.on('pageerror',lambda e:errs.append(str(e)));c.route(re.compile(r'https://www\.youtube\.com/.*'),lambda r:r.fulfill(body=PAGE,content_type='text/html; charset=utf-8'))
        y.goto('https://www.youtube.com/results?search_query=x');y.wait_for_selector('#a0>.kqadd');y.wait_for_timeout(400)
        n=lambda s:y.locator(s+'>.kqadd').count();ok('มีปุ่มบนรูปทุกแบบ',n('#a0')==n('#a1')==n('#a2')==1);ok('ไม่มีบนตัวเล่น ชื่อเพลง และลิงก์ในข้อความ',n('#ico')==0 and n('#end')==0 and n('#title')==0)
        def hit(i,wait=700):
            r=y.locator(i).bounding_box();y.mouse.move(r['x']+200,r['y']+120);y.wait_for_timeout(wait);y.mouse.move(r['x']+26,r['y']+26,steps=5);y.mouse.click(r['x']+26,r['y']+26);y.wait_for_timeout(700)
        hit('#a0');ok('คลิกเดียวเข้าคิว แม้ตัวอย่างเล่นทับรูป',Q()==['demoSong000']);ok('ขึ้นถูกและข้อความ',y.inner_text('#a0>.kqadd')=='✓' and y.inner_text('#kqsay')=='เพิ่มเข้าคิวแล้ว');y.screenshot(path='/tmp/e_yt.png')
        hit('#a1');hit('#a2');ok('ลิงก์ในเพลย์ลิสต์และ Shorts',Q()==['demoSong000','demoSong001','demoSong002']);ok('ไม่เปิดคลิป',y.evaluate('nav')==0)
        hit('#a1');ok('เพลงซ้ำบอกเหตุผล: '+y.inner_text('#kqsay'),'อยู่ในคิวแล้ว' in y.inner_text('#kqsay') and len(Q())==3)
        y.evaluate("I=>{const d=document.createElement('div');d.className='c';d.innerHTML='<a id=a3 href=\"/watch?v=demoSong003\">'+I+'</a>';document.querySelector('#more').append(d)}",I);y.wait_for_selector('#a3>.kqadd',timeout=3000);y.evaluate("document.querySelector('#a3').href='/watch?v=demoSong004'");y.wait_for_timeout(500);hit('#a3');ok('คลิปที่โหลดเพิ่มและกล่องที่ถูกใช้ซ้ำ',Q()[-1]=='demoSong004' and n('#a3')==1)
        y.evaluate("document.querySelector('#a0>.kqadd').remove()");y.wait_for_timeout(600);ok('ถูกลบแล้วกลับมาเอง',n('#a0')==1)
        k=y.evaluate("()=>{document.querySelector('#a3>.kqadd').click();return 1}");y.wait_for_timeout(400);ok('สคริปต์ในหน้าสั่งแทนไม่ได้',len(Q())==4)
        y.mouse.move(700,820);y.wait_for_timeout(200);ok('ปุ่มลอยหายเมื่อออกจากรูป',y.locator('.kqhot').is_hidden())
        r=y.evaluate("()=>new Promise(r=>{let n=0;const o=new MutationObserver(()=>n++);o.observe(document.body,{childList:true,subtree:true,attributes:true});setTimeout(()=>r(n),1500)})");ok(f'อยู่เฉย ๆ ไม่วนแก้หน้า ({r})',r==0)
        a.terminate();a.wait();hit('#a1',3600);ok('โปรแกรมปิดอยู่ก็บอก: '+y.inner_text('#kqsay'),'เปิดโปรแกรม' in y.inner_text('#kqsay'));ok('ไม่มี error '+str(errs[:3]),not errs)
    c.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
