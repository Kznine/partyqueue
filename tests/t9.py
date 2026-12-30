# ธีมปีใหม่: เปิดเองตามวันที่ ปิดเปิดได้ นับถอยหลัง และเที่ยงคืน บนทีวี แอป และมือถือ
import subprocess,os,shutil,time,sys,re,base64,io,datetime
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2);L='http://localhost:8080';F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/h_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=60);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
NOV=datetime.datetime(2026,11,10,20,0,0);NYE=datetime.datetime(2026,12,29,20,0,0);END=datetime.datetime(2026,12,31,23,59,34);JAN=datetime.datetime(2027,1,3,12,0,0)
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox']);errs=[]
    def page(w,h,at,url):
        c=b.new_context(viewport={'width':w,'height':h},locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.clock.install(time=at);p.goto(L+url);p.wait_for_timeout(1300);return p
    P=lambda p,u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    fest=lambda p:p.evaluate('document.documentElement.dataset.fest||""');N=lambda p:p.locator('.nye:visible').all_inner_texts()
    # หน้าเต็มจอปิดไว้ ชุดนี้ดูกล่องเล็ก ส่วนหน้าเต็มจออยู่ใน t19
    z=page(800,600,NOV,'/control');P(z,'/api/ctl',{'do':'eveOn','on':False});z.close()
    # พื้นอ่านออก: ตัวหนังสือขาวบนปุ่มไล่สี และสีเน้นบนพื้น
    p=page(1440,860,NOV,'/control?app=1');ok('นอกช่วงปีใหม่ธีมไม่เปิดเอง',fest(p)=='' and N(p)==[] and p.locator('.sky').count()==0);p.click('#qtabs [data-t=s]');p.click('#qset .sw:has-text("ธีมปีใหม่")');p.wait_for_timeout(500);ok('เปิดเองได้จากสวิตช์',fest(p)=='ny' and p.locator('.sky').count()==1 and N(p)==[]);p.click('#qset .sw:has-text("ธีมปีใหม่")');p.wait_for_timeout(500);ok('ปิดแล้วกลับเป็นธีมเดิม',fest(p)=='' and p.locator('.sky').count()==0)
    q=page(1440,860,NYE,'/control?app=1');ok('ตั้งปิดไว้แล้วไม่เปิดเอง',fest(q)=='');q.click('#qtabs [data-t=s]');q.click('#qset .sw:has-text("ธีมปีใหม่")');q.click('#qtabs [data-t=q]');q.wait_for_timeout(600);print(N(q));ok('แอปนับถอยหลัง',fest(q)=='ny' and any('2570' in x and '2 วัน' in x for x in N(q)));p.close()
    P(q,'/api/add',{'vid':'demoSong000'});P(q,'/api/add',{'vid':'demoSong001'});P(q,'/api/add',{'vid':'demoSong002'});q.wait_for_timeout(5500);shot(q,'app');q.click('#nav .foot button:last-child');q.wait_for_timeout(1200);shot(q,'app2')
    tv=page(1600,900,END,'/tv');shot(tv,'start');tv.click('#begin');tv.wait_for_timeout(5500);t=N(tv);print(t);ok('ทีวีนับถอยหลัง',len(t)==1 and 'นับถอยหลัง' in t[0]);shot(tv,'tv')
    box=tv.evaluate("(()=>{const r=s=>document.querySelector(s).getBoundingClientRect(),v=r('#screen'),n=[...document.querySelectorAll('.nye')].find(e=>e.offsetParent).getBoundingClientRect();return n.left>=v.right||n.top>=v.bottom})()");ok('กล่องนับถอยหลังไม่ทับวิดีโอ',box)
    for _ in range(40):
        if any('พร้อมกัน' in x for x in N(tv)): break
        tv.wait_for_timeout(300)
    ok('สิบวินาทีสุดท้ายตัวใหญ่',any('พร้อมกัน' in x for x in N(tv)));shot(tv,'ten');s0=tv.evaluate('__p.s')
    for _ in range(50):
        if any('สวัสดีปีใหม่' in x for x in N(tv)): break
        tv.wait_for_timeout(300)
    ok('เที่ยงคืนขึ้นคำอวยพร เพลงไม่สะดุด',any('สวัสดีปีใหม่' in x and '2570' in x for x in N(tv)) and tv.evaluate('__p.s')==1);tv.wait_for_timeout(5000);shot(tv,'midnight');tv.wait_for_timeout(2500);shot(tv,'midnight2')
    ok('พลุแตกตอนเที่ยงคืน',tv.evaluate("(()=>{const c=document.querySelector('.sky'),d=c.getContext('2d').getImageData(0,40,c.width,c.height-40).data;let n=0;for(let i=3;i<d.length;i+=4)n+=d[i]>60;return n})()")>800)
    ok('ไม่ล้นจอ',tv.evaluate("document.querySelector('aside').scrollWidth<=document.querySelector('aside').clientWidth+1&&document.documentElement.scrollWidth<=innerWidth"))
    fps=tv.evaluate("new Promise(r=>{let n=0,t=performance.now();const f=()=>{n++;performance.now()-t>2000?r(n/2):requestAnimationFrame(f)};f()})");print('fps',fps)
    g=page(390,844,JAN,'/');shot(g,'join');g.fill('#name','มายด์');g.click('#join .btn.go');g.wait_for_timeout(1500);print(N(g));ok('มือถือแขกได้ธีมด้วย',fest(g)=='ny' and any('สวัสดีปีใหม่' in x and '2570' in x for x in N(g)));shot(g,'phone')
    mi=page(480,270,NYE,'/tv?mini=1');ok('ตัวเล่นเล็กไม่มีพลุ',mi.locator('.sky').count()==0)
    P(q,'/api/ctl',{'do':'fest','on':False});q.wait_for_timeout(600);ok('ปิดแล้วทุกจอเปลี่ยนพร้อมกัน',[fest(x) for x in(q,tv,g)]==['','','']);ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
