# วงล้อปาร์ตี้: ผลที่ชี้ตรงกับที่เครื่องหลักสุ่ม ไม่ทับวิดีโอ แก้ชื่อและรางวัลได้ หลบเที่ยงคืน และใช้บนมือถือได้
import subprocess,os,shutil,time,sys,base64,io,datetime
from playwright.sync_api import sync_playwright
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';lg=open('/tmp/kq.log','w');L='http://localhost:8080';F=[0];shutil.rmtree('/tmp/kqd',ignore_errors=True)
off=int((datetime.datetime(2026,12,31,21).timestamp()-time.time())*1000)
a=subprocess.Popen(['/tmp/kq'],env=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*',KQ_CLOCK=str(off)),stdout=lg,stderr=lg);time.sleep(1.3)
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/v_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=62);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
OVER="(()=>{const r=document.querySelector('#screen').getBoundingClientRect(),v=document.querySelector('#video');for(let i=1;i<8;i++)for(let j=1;j<8;j++){const e=document.elementFromPoint(r.left+r.width*i/8,r.top+r.height*j/8);if(!v.contains(e))return e?.id||e?.className||'?'}return r.width>=200&&r.height>=200&&r.right<=innerWidth&&r.bottom<=innerHeight?'':'size '+[r.left,r.top,r.width,r.height]})()"
CUT="[...document.querySelectorAll('#whr>*')].filter(e=>!e.hidden).map(e=>e.getBoundingClientRect()).every(r=>r.left>=0&&r.right<=innerWidth+1&&r.top>=0)&&document.querySelector('#whr').getBoundingClientRect().left>=document.querySelector('#whl').getBoundingClientRect().right-2&&document.querySelector('#whs').getBoundingClientRect().bottom<=document.querySelector('#screen').getBoundingClientRect().top+2"
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--autoplay-policy=no-user-gesture-required']);errs=[]
    def page(w,h,url,**k):
        c=b.new_context(viewport={'width':w,'height':h},locale='th-TH',**k);c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+url);p.wait_for_timeout(700);return p
    P=lambda p,u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    ST=lambda p:p.evaluate('import("/assets/app.js").then(m=>m.live.st)');VIS=lambda p:p.evaluate("!document.querySelector('#wheel').hidden")
    end=lambda p:p.wait_for_function("document.querySelector('#wheel').classList.contains('end')&&!document.querySelector('#wheel').hidden",timeout=12000)
    tv=page(1600,900,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c=page(1440,900,'/control?app=1');P(c,'/api/add',{'vid':'demoSong000'});P(c,'/api/add',{'vid':'demoSong001'});c.wait_for_timeout(1200)
    c.click('#nav [data-k=wheel]');c.wait_for_timeout(700);shot(c,'empty');c.click('#wgo [data-w=who]');c.wait_for_timeout(400);ok('ยังไม่มีชื่อบอกให้ใส่ก่อน','2 คน' in c.inner_text('#toasts'))
    c.fill('#wname','มะนาว, พี่โต้ง, น้องฟ้า, เจ, ป้าแต๋ว, บอส, แพรวพรรณราย, กอล์ฟ');c.press('#wname','Enter');c.wait_for_timeout(600);ok('เพิ่มหลายชื่อพร้อมกัน',c.locator('#wnames .tag').count()==8);shot(c,'page')
    c.click('#wnames .tag:has-text("เจ") button >> nth=0');c.wait_for_timeout(400);ok('พักชื่อได้',c.locator('#wnames .tag.off').count()==1)
    c.fill('#witem','50 บาท');c.click('form:has(#witem) .btn');c.wait_for_timeout(400);ok('เพิ่มรางวัลเอง',c.locator('#witems .tag:has-text("50 บาท")').count()==1);c.click('#witems .tag:has-text("50 บาท") .del');c.wait_for_timeout(400);ok('ลบรางวัลได้',c.locator('#witems .tag:has-text("50 บาท")').count()==0)
    # ---- หมุนชื่อแล้วต่อด้วยรางวัล
    c.click('#wgo [data-w=both]');tv.wait_for_timeout(1500);ok('ขึ้นจอทีวี เพลงยังเล่น',VIS(tv) and tv.evaluate('__p.s')==1);v=tv.evaluate(OVER);print(v);ok('ไม่ทับวิดีโอ',v=='');shot(tv,'spin');fps=tv.evaluate("new Promise(r=>{let n=0,t=performance.now();const f=()=>{n++;performance.now()-t>2000?r(n/2):requestAnimationFrame(f)};f()})");print('fps',fps)
    r=P(c,'/api/wheel/set',{'do':'spin','text':'who'});ok('หมุนซ้อนไม่ได้','error' in r)
    end(tv);w=ST(tv)['wheel'];who=w['list'][w['pick']];tv.wait_for_timeout(900);print(who,w['list']);ok('ชื่อที่ชี้ตรงกับที่สุ่ม',tv.inner_text('#who')==who and 'เจ' not in w['list']);ok('ข้อความไม่ล้น',tv.evaluate(CUT));shot(tv,'name')
    tv.wait_for_function("document.querySelector('#whw').textContent!==''",timeout=8000);tv.wait_for_timeout(1500);shot(tv,'prize_spin');end(tv);w=ST(tv)['wheel'];tv.wait_for_timeout(900);ok('รางวัลของคนเดิม',w['who']==who and tv.inner_text('#whw')==who and tv.inner_text('#who').strip()==w['list'][w['pick']]);ok('ข้อความไม่ล้นตอนรางวัล',tv.evaluate(CUT));shot(tv,'prize');c.wait_for_timeout(300);t=c.inner_text('#wres');print(t);ok('หน้าควบคุมบอกผล',who in t and w['list'][w['pick']] in t);shot(c,'result')
    x=tv.evaluate("import('/assets/eve.js').then(m=>[m.heard.peg||0,m.heard.win||0])");print(x);ok('มีเสียงหมุดและเสียงได้ผล',x[0]>20 and x[1]==2)
    # ---- ผลที่เข็มชี้จริงทุกครั้ง รวมรายการน้อยที่วนซ้ำ
    g=c.evaluate("""async()=>{const {wheelView}=await import('/assets/wheel.js');const out=[];for(let n=2;n<=40;n+=3){const v=wheelView();const box=document.createElement('div');box.style.cssText='position:fixed;left:0;top:0;width:200px';box.append(v.el);document.body.append(box);const list=Array.from({length:n},(_,i)=>'x'+i);for(const pick of [0,n>>1,n-1])for(const turn of [.12,.5,.88]){v.go({list,pick,turn,dur:1},{now:true});if(v.at!==list[pick])out.push([n,pick,turn,v.at])}box.remove()}return out}""");print(g);ok('เข็มชี้ตรงผลทุกขนาดวงล้อ',g==[])
    # ---- กลับหน้าปกติ และหน้าจอโหลดใหม่ไม่หมุนซ้ำ
    tv.reload();tv.wait_for_timeout(500)
    if not tv.evaluate('kqOn()'): tv.click('#begin')
    tv.wait_for_timeout(1200);ok('โหลดใหม่เห็นผลเดิมทันที',VIS(tv) and tv.inner_text('#who').strip()==w['list'][w['pick']]);c.click('#wclose');tv.wait_for_timeout(700);ok('ปิดแล้ววิดีโอกลับที่เดิม',not VIS(tv) and tv.evaluate("document.querySelector('#video').style.left")=='' and tv.evaluate(OVER)=='');shot(tv,'closed')
    # ---- ยาวสุดและจอเล็ก
    P(c,'/api/wheel/set',{'do':'addItem','text':'ร้องเพลงคู่กับคนที่นั่งไกลที่สุดในห้องนี้'});s=c.evaluate("fetch('/api/wheel').then(r=>r.json())")
    for i in s['items'][:-1]:
        if i['t']!='1 ช็อต': P(c,'/api/wheel/set',{'do':'item','text':i['t'],'on':False})
    sm=page(1280,720,'/tv');sm.click('#begin');sm.wait_for_timeout(900)
    for k in range(6):
        P(c,'/api/wheel/set',{'do':'spin','text':'what'});sm.wait_for_timeout(400);end(sm);sm.wait_for_timeout(700)
        if len(sm.inner_text('#who'))>20: break
    ok('ข้อความยาวไม่ล้น '+sm.inner_text('#who').strip(),sm.evaluate(CUT) and sm.evaluate(OVER)=='');shot(sm,'long')
    # ---- เที่ยงคืนมาก่อน
    c.click('#nav [data-k=home]');c.wait_for_timeout(300);c.click('#v-home .evetry');sm.wait_for_timeout(1200);ok('ซ้อมนับถอยหลังแล้ววงล้อหลบ',not VIS(sm) and not sm.evaluate("document.querySelector('#eve').hidden") and sm.evaluate(OVER)=='');r=P(c,'/api/wheel/set',{'do':'spin','text':'what'});ok('ระหว่างนับหมุนไม่ได้','error' in r);P(c,'/api/ctl',{'do':'eveStop'})
    # ---- มือถือของเจ้าของงาน
    ph=page(390,844,'/control',has_touch=True,is_mobile=True);ph.click('#nav [data-k=ppl]');ph.wait_for_timeout(700);ph.click('#towheel');ph.wait_for_timeout(900);ok('มือถือเปิดวงล้อได้ ไม่ล้นจอ',ph.is_visible('#wgo') and ph.evaluate("document.documentElement.scrollWidth<=innerWidth&&document.querySelector('#v-wheel').scrollWidth<=document.querySelector('#v-wheel').clientWidth+1"));shot(ph,'phone')
    gst=page(390,844,'/',has_touch=True,is_mobile=True);r=gst.evaluate("fetch('/api/wheel').then(r=>r.status)");print('guest',r)
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
