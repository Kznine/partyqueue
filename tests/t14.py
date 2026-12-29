# ผลค้นหาเฉพาะเพลงและเลื่อนโหลดต่อ
import sys,json,urllib.request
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
    J=lambda u:p.evaluate('u=>fetch(u).then(r=>r.json())',u);ST=lambda:p.evaluate('import("/assets/app.js").then(m=>m.live.st)')
    P=lambda u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    get=lambda u:json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(B+u))
    p.evaluate('fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"key",value:"GOODKEY"})})');p.wait_for_timeout(900);J('/api/ready');p.reload();p.wait_for_timeout(1200)
    G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(L+'/');g.wait_for_timeout(900)
    if g.is_visible('#name'): g.fill('#name','พี่ต้น');g.click('#join .btn.go')
    g.wait_for_selector('.moods');g.wait_for_timeout(700)
    n=lambda:get('/n')['search']
    def S(x,q): x.fill('#find',q);x.press('#find','Enter');x.wait_for_selector('.card');x.wait_for_timeout(1300)
    cnt=lambda x:x.locator('.card').count()
    def down(x,k=1):
        for _ in range(k): x.evaluate("()=>{const e=document.querySelector('.search .end');e.scrollIntoView({block:'end'})}");x.wait_for_timeout(450)
    S(g,'วงเยอะ');a0=cnt(g);ok(f'เปิดมาไม่โหลดทั้งหมด {a0}',20<=a0<=40 and n()==1);t0=g.locator('.card b').all_inner_texts()
    ok('มีแต่เพลง',not [x for x in t0 if x.split()[1].endswith('5')]);shot(g,'first')
    for _ in range(12):
        if g.locator('.cards .mid').count(): break
        down(g)
    ok('เพลงของศิลปินต่อท้ายไม่เสียโควตา',n()==1 and 'เพลงอื่นของ วงเยอะ' in g.locator('.cards .mid').first.inner_text());g.locator('.cards .mid').first.scroll_into_view_if_needed();shot(g,'mid')
    down(g,30);q1=n();v=g.eval_on_selector_all('.card img','l=>l.map(x=>x.getAttribute("src"))');t1=g.locator('.card b').all_inner_texts();print(len(v),q1)
    ok('เลื่อนได้จนครบ ไม่ซ้ำ',len(v)>130 and len(set(v))==len(v) and 'ครบแล้ว' in g.inner_text('.end') and q1==3);ok('ยังมีแต่เพลง',not [x for x in t1 if x.split()[1].endswith('5')]);shot(g,'last')
    ok('มือถือไม่ล้น',g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    g.locator('.card .btn.go').last.click();g.wait_for_timeout(900);ok('เพิ่มเพลงท้าย ๆ ได้',ST()['now'] is not None)
    g.evaluate('scrollTo(0,0)');g.click('.chips button:text-is("แสดงสด")');g.wait_for_timeout(500);ok('กรองแสดงสดจากทุกหน้า',all('แสดงสด' in x for x in g.locator('.card b').all_inner_texts()) and cnt(g)>10)
    S(g,'วงเยอะ');ok('ค้นซ้ำไม่เสียโควตา',n()==q1);g.click('.chips button:text-is("คาราโอเกะ")');g.wait_for_timeout(600);g.wait_for_selector('button:text-is("หาคาราโอเกะเพิ่ม")');ok('ตัวกรองไม่ไล่กินโควตาเอง',n()==q1);g.click('button:text-is("หาคาราโอเกะเพิ่ม")');g.wait_for_timeout(1500);ok('คาราโอเกะที่ลงผิดหมวดยังเจอ',cnt(g)>=15 and n()==q1+1 and all('คาราโอเกะ' in x for x in g.locator('.card b').all_inner_texts()));shot(g,'kara')
    # หน้าควบคุมบนคอม จอกว้างต้องไม่ไล่โหลดเองโดยไม่เลื่อน
    w=c.new_page();w.on('pageerror',lambda e:errs.append(str(e)));w.goto(L+'/control');w.wait_for_timeout(1200);w.click('[data-k=find]') if w.locator('[data-k=find]').first.is_visible() else 0;q2=n();S(w,'วงเยอะ แสดงสด');w.wait_for_timeout(2500);ok('หน้าควบคุมค้นแล้วใช้โควตาครั้งเดียว',n()==q2+1);shot(w,'wide')
    a0=cnt(w);down(w,6);ok('หน้าควบคุมเลื่อนได้',cnt(w)>=a0 and 'ผลการค้นหาจาก YouTube' in w.inner_text('.end'))
    S(w,'โซดาซ่า');ok('ค้นปกติยังได้',cnt(w)>=2 and not any('REACTION' in x for x in w.locator('.card b').all_inner_texts()))
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
