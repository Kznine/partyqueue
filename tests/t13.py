# ค้นหาทนพิมพ์ผิด ประหยัดโควตา และแนะนำตามศิลปินจริง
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
    n={x['id']:x['songs'] for x in J('/api/ready')['cats']}
    G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(L+'/');g.wait_for_timeout(900)
    if g.is_visible('#name'): g.fill('#name','พี่ต้น');g.click('#join .btn.go')
    g.wait_for_selector('.moods');g.wait_for_timeout(700)
    first=lambda:g.locator('.hits .hit b').first.inner_text()
    def typ(q): g.fill('#find',q);g.wait_for_timeout(700)
    for q,w in [('คูกัด','คู่กัด'),('คู่กัดเบิร์ด','คู่กัด'),('danceing queen','Dancing Queen')]: typ(q);ok(f'พิมพ์ {q} เจอ {w}',w in first())
    typ('สนหน');ok('ลืมเปลี่ยนภาษายังเจอ','LOSO' in g.locator('.hits .hit .sub').first.inner_text() and g.is_visible('.fix2'));shot(g,'fix');g.click('.fix2');g.wait_for_timeout(700);ok('กดแก้คำแล้วเปลี่ยนให้',g.input_value('#find')=='loso' and not g.is_visible('.fix2'))
    typ('บอดี้สแลม');ok('ชื่อไทยเจอวงชื่ออังกฤษ',g.is_visible('[data-who=bodyslam]'));g.click('[data-who=bodyslam]');g.wait_for_timeout(700);ok('กดศิลปินแล้วเห็นเพลง',g.input_value('#find')=='bodyslam' and all('bodyslam' in x.lower() for x in g.locator('.hits .hit .sub').all_inner_texts()));shot(g,'who')
    ok('พิมพ์ไปเรื่อย ๆ ไม่เสียโควตา',get('/n')['search']==0)
    S=lambda q:(typ(q),g.press('#find','Enter'),g.wait_for_timeout(900));S('หมุนไปกับฉัน โซดาซ่า');a1=get('/n')['search'];ok('ค้นจริงได้ผล',a1>=1 and g.locator('.card').count()>0)
    S('โซดาซ่า หมุนไปกับฉัน mv');S('หมุนไปกับฉัน  โซดาซ่า');ok('คำค้นเดิมสลับคำไม่เสียโควตา',get('/n')['search']==a1)
    S('คืนนี้ยังไม่กลับ');k=g.locator('.card').count();g.click('.chips button:text-is("ต้นฉบับ")');g.wait_for_timeout(300);o=g.locator('.card b').all_inner_texts();ok('กรองเฉพาะต้นฉบับ',0<len(o)<k and not any('คาราโอเกะ' in x or 'Karaoke' in x for x in o));shot(g,'orig')
    g.click('.chips button:text-is("คาราโอเกะ")');g.wait_for_timeout(300);ok('กรองคาราโอเกะ',g.locator('.card').count()==k-len(o))
    get('/quota?on=1');S('แสงสุดท้าย');ok('โควตาหมดยังเลือกเพลงในเครื่องได้','แสงสุดท้าย' in g.locator('.card b').first.inner_text() and 'มีในเครื่อง' in g.inner_text('.search'));shot(g,'quota');S('xqzzz kkqq');ok('ไม่มีในเครื่องก็บอกเหตุผล',g.locator('.card').count()==0 and g.is_visible('.note'));get('/quota?off=1')
    # แนะนำ: แขกเพิ่มเพลงร็อก แถวสำหรับคุณต้องขึ้นเฉพาะคนนั้น
    g.fill('#find','');g.wait_for_timeout(700);ok('ยังไม่เพิ่มเพลงไม่มีแถวสำหรับคุณ','สำหรับคุณ' not in g.locator('h2').all_inner_texts())
    for q in ['LABANOON','LOSO']: typ(q);g.locator('.hits .hit .btn:text-is("เพิ่ม")').first.click();g.wait_for_timeout(900)
    g.fill('#find','');g.wait_for_timeout(1200);h2=g.locator('h2').all_inner_texts();w=g.locator('.rail').first.locator('.sub').all_inner_texts();print(h2,w);ok('แถวสำหรับคุณตามศิลปินที่เลือก',h2[0]=='สำหรับคุณ' and any('LABANOON' in x or 'LOSO' in x for x in w));shot(g,'you')
    x=g.evaluate('fetch("/api/home").then(r=>r.json())');q=[s['vid'] for s in [ST()['now'],*ST()['queue']] if s];v=[s['vid'] for s in x['you']+x['picks']];ok('ไม่แนะนำเพลงที่อยู่ในคิวหรือซ้ำกัน',len(set(v))==len(v) and not set(v)&set(q))
    ok('มือถือไม่ล้น',g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    ok('เจ้าของงานไม่เห็นแถวของแขก',not J('/api/home')['you'] and len(J('/api/home')['picks'])>=4)
    # คลังเพลงในแอป
    p.click('#nav [data-k=home]');p.wait_for_timeout(900);shot(p,'home');p.click('#nav [data-k=sets]');p.wait_for_timeout(600);p.fill('#sfind','เชือกวิเสด');p.wait_for_timeout(700);ok('คลังเพลงค้นแบบสะกดผิดได้','เชือกวิเศษ' in p.locator('#found .hit b').first.inner_text());p.fill('#sfind','โลโซ');p.wait_for_timeout(700);ok('คลังเพลงเจอศิลปินจากชื่อไทย',p.locator('#found .hit').count()>=2 and p.locator('#found .chips button').count()>=1);shot(p,'lib')
    # ข้ามเพลงเร็ว ๆ แล้วระบบจำ
    P('/api/sets/do',{'do':'one','vid':n['r-fun'][0]['vid']});p.wait_for_timeout(2500);P('/api/ctl',{'do':'next'});p.wait_for_timeout(500);d=json.load(open('/tmp/kqd/data.json',encoding='utf8')) if os.path.exists('/tmp/kqd/data.json') else {};print(list(d)[:20])
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
