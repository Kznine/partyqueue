# ช่องดูจอทีวีในหน้าควบคุม: ภาพตรงกับทีวี ไม่มีเสียงหรือตัวเล่นที่สอง และทีวีทำงานเหมือนเดิม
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
CUT0="[...document.querySelectorAll('#whr>*')].filter(e=>!e.hidden).map(e=>e.getBoundingClientRect()).every(r=>r.left>=0&&r.right<=innerWidth+1&&r.top>=0)&&document.querySelector('#whr').getBoundingClientRect().left>=document.querySelector('#whl').getBoundingClientRect().right-2&&document.querySelector('#whs').getBoundingClientRect().bottom<=document.querySelector('#screen').getBoundingClientRect().top+2"
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--autoplay-policy=no-user-gesture-required']);errs=[]
    def page(w,h,url,**k):
        c=b.new_context(viewport={'width':w,'height':h},locale='th-TH',**k);c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+url);p.wait_for_timeout(700);return p
    P=lambda p,u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    ST=lambda p:p.evaluate('import("/assets/app.js").then(m=>m.live.st)');VIS=lambda p:p.evaluate("!document.querySelector('#wheel').hidden")
    end=lambda p:p.wait_for_function("document.querySelector('#wheel').classList.contains('end')&&!document.querySelector('#wheel').hidden",timeout=12000)    tv=page(1600,900,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c=page(1440,900,'/control?app=1');P(c,'/api/add',{'vid':'demoSong000'});P(c,'/api/add',{'vid':'demoSong001'})
    MON=lambda p,big=False:next((x for x in p.frames if 'watch=1' in x.url),None)
    c.wait_for_timeout(5500);f=MON(c);ok('ช่องดูจอขึ้นเองในแอปเมื่อเปิดจอทีวี',bool(f) and c.is_visible('#pvo .mon iframe'));T=ST(tv)['tv']
    x=f.evaluate("[document.querySelector('#title').textContent,document.querySelectorAll('.queue li').length,innerWidth,innerHeight,typeof YT,document.querySelectorAll('iframe,video,audio').length,performance.getEntriesByType('resource').filter(r=>/\\/events|youtube/.test(r.name)).length,!!document.querySelector('#screen img').naturalWidth]");print(x)
    ok('เห็นเพลงเดียวกับทีวี',x[0]==tv.inner_text('#title') and x[0]!='');ok('วาดเท่าขนาดจอทีวีจริง',x[2:4]==[1600,900]);ok('ไม่มีตัวเล่นที่สองและไม่เปิดสายใหม่',x[4]=='undefined' and x[5]==0 and x[6]==0 and x[7]);ok('บอกว่าทีวีปกติ','ปกติ' in c.inner_text('#pvo .mst'))
    a1=tv.evaluate('__p.t');c.wait_for_timeout(2000);a2=tv.evaluate('__p.t');t1=f.inner_text('#time span >> nth=0');t2=tv.inner_text('#time span >> nth=0');print(a1,a2,t1,t2);ok('ทีวียังเล่นไม่สะดุด',1.5<a2-a1<2.8 and tv.evaluate('__p.s')==1 and ST(tv)['tv']==T);S=lambda t:int(t.split(':')[0])*60+int(t.split(':')[1]);ok('เวลาตรงกัน',abs(S(t1)-S(t2))<=1);shot(c,'app');shot(tv,'real')
    ok('เนื้อร้องขึ้นเหมือนกัน',f.evaluate("document.querySelector('#lines').textContent")==tv.evaluate("document.querySelector('#lines').textContent"))
    c.click('#monup');c.wait_for_timeout(3500);f=MON(c);ok('ขยายได้ เหลือช่องเดียว',c.is_visible('#monbig iframe') and sum('watch=1' in x.url for x in c.frames)==1);shot(c,'big')
    # ---- ข้ามเพลง หยุด และข้อความ
    n=len(tv.evaluate('__log'));P(c,'/api/ctl',{'do':'next'});c.wait_for_timeout(4500);ok('ข้ามเพลงแล้วเปลี่ยนตาม',f.inner_text('#title')==tv.inner_text('#title') and tv.evaluate('__p.v')=='demoSong001' and len(tv.evaluate('__log'))==n+1)
    P(c,'/api/ctl',{'do':'say','text':'อาหารมาแล้ว'});c.wait_for_timeout(500);ok('ข้อความขึ้นเหมือนกัน',f.is_visible('#say') and tv.is_visible('#say'));P(c,'/api/ctl',{'do':'play','on':False});c.wait_for_timeout(3200);ok('บอกว่าหยุดอยู่','หยุด' in c.inner_text('#monbig .mst') and tv.evaluate('__p.s')==2);P(c,'/api/ctl',{'do':'play','on':True});c.wait_for_timeout(800);ok('เล่นต่อได้',tv.evaluate('__p.s')==1)
    # ---- วงล้อและนับถอยหลัง
    P(c,'/api/wheel/set',{'do':'spin','text':'what'});c.wait_for_timeout(9500);ok('วงล้อขึ้นผลเดียวกัน',f.is_visible('#wheel') and f.inner_text('#who').strip()==tv.inner_text('#who').strip()!='');shot(c,'wheel');P(c,'/api/wheel/set',{'do':'close'})
    P(c,'/api/ctl',{'do':'eveTry'});c.wait_for_timeout(1500);tv.evaluate("import('/assets/eve.js').then(m=>import('/assets/app.js').then(a=>{const T=a.live.st.eve.at;window.__left=()=>T-m.now()}))")
    tv.wait_for_function('window.__left&&__left()<5000',timeout=40000);ok('นับถอยหลังตรงกัน',f.is_visible('#eve') and abs(int(f.inner_text('#even'))-int(tv.inner_text('#even')))<=1);shot(c,'ten')
    x=f.evaluate("import('/assets/eve.js').then(m=>[m.heard.at,m.heard.booms,m.heard.ready])");print(x);ok('ช่องดูจอไม่มีเสียงนับ',x==[-1,0,False]);ok('ทีวีมีเสียงนับ',tv.evaluate("import('/assets/eve.js').then(m=>m.heard.at)")>5)
    tv.wait_for_function('__left()<-1500',timeout=20000);ok('เที่ยงคืนเพลงเริ่มบนทีวีตามเดิม',tv.evaluate('[__p.v,__p.s,!!__p.m].join()')=='YHfvQHFZ9-U,1,false' and f.inner_text('#even')==tv.inner_text('#even'));shot(c,'go');x=f.evaluate("import('/assets/eve.js').then(m=>m.heard.booms)");ok('พลุในช่องดูจอไม่มีเสียง',x==0);P(c,'/api/ctl',{'do':'eveStop'})
    c.click('#monbig .head .btn');c.wait_for_timeout(700);ok('ปิดแล้วกลับเป็นช่องเล็ก',c.is_visible('#pvo .mon iframe') and not c.is_visible('#monbig'))
    # ---- มือถือของเจ้าของงาน
    ph=page(390,844,'/control',has_touch=True,is_mobile=True);ph.click('#nav [data-k=ppl]');ph.wait_for_timeout(600);ph.click('#tomon');ph.wait_for_timeout(3500);r=ph.evaluate("(()=>{const r=document.querySelector('#monbig .mbox').getBoundingClientRect(),i=document.querySelector('#monbig iframe').getBoundingClientRect();return [r.width,i.left>=r.left-1&&i.right<=r.right+1&&i.top>=r.top-1&&i.bottom<=r.bottom+1,document.documentElement.scrollWidth<=innerWidth]})()");print(r);ok('มือถือดูจอได้ ไม่ล้น',r[0]>250 and r[1] and r[2]);shot(ph,'phone')
    ok('เปิดหน้าดูตรง ๆ กลายเป็นจอทีวีปกติ',(lambda p:(p.wait_for_timeout(500),'watch' not in p.url)[1])(page(900,600,'/tv?watch=1')))
    # ---- เล่นในแอปแทนทีวี แล้วทีวีดับ
    tv.close();c.wait_for_timeout(12500);print(c.inner_text('#pvo .mst'));ok('ทีวีปิดแล้วบอก','ไม่ตอบ' in c.inner_text('#pvo .mst'))
    c.click('#pvo>.go');c.wait_for_timeout(2500);m1=next(x for x in c.frames if 'mini=1' in x.url);ok('กดเล่นที่นี่ได้ ช่องดูจอหายไป',m1.evaluate('kqOn()&&__p.s')==1 and MON(c) is None and not c.is_visible('#pvo'));shot(c,'here')

    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
