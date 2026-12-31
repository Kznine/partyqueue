# หน้านาฬิกาบนจอทีวี: เวลาจริง คลื่นเสียง เพลง คิว เพลงเล่นต่อตอนสลับ วงล้อกับนับถอยหลังยังมาก่อน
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
    LAY="(()=>{const B=(q)=>document.querySelector(q).getBoundingClientRect(),r=['#ckt','#ckv','#cks','#ckd','#ckr'].map(B);const o=[];for(const [i,x] of r.entries())if(x.left<0||x.right>innerWidth+1||x.top<0||x.bottom>innerHeight+1)o.push('out '+i);const v=document.querySelector('#stage').hidden?null:B('#screen');if(v)for(const [i,x] of r.entries())if(x.right>v.left+1&&x.bottom>v.top+1&&x.left<v.right)o.push('over '+i);if(r[0].right>r[4].left)o.push('time>list');if(r[0].bottom>r[1].top+2||r[1].bottom>r[2].top+2)o.push('stack');const c=B('#ckt span');if(c.right>r[4].left||c.top<B('#cktop').bottom-c.height*.2)o.push('digits');return o.join()})()"
    WAVE="(()=>{const c=document.querySelector('#ckv canvas'),d=c.getContext('2d').getImageData(0,0,c.width,c.height).data;let n=0;for(let i=3;i<d.length;i+=4)n+=d[i]>40;return [n,c.toDataURL().length+c.toDataURL().slice(-400)]})()"
    tv=page(1600,900,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c=page(1440,900,'/control?app=1')
    for i in range(7): P(c,'/api/add',{'vid':f'demoSong00{i}'})
    tv.wait_for_timeout(5000);n=len(tv.evaluate('__log'));a1=tv.evaluate('__p.t');c.wait_for_timeout(300);c.click('#monup');c.wait_for_timeout(500);a1=tv.evaluate('__p.t');c.click('#monbig .faces [data-f=clock]');tv.wait_for_timeout(2000);a2=tv.evaluate('__p.t');print(a1,a2)
    ok('สลับจากแอปแล้วทีวีเป็นนาฬิกา',tv.is_visible('#clock') and ST(tv)['face']=='clock');ok('เพลงเล่นต่อไม่เริ่มใหม่',1.8<a2-a1<3.6 and tv.evaluate('__p.s')==1 and len(tv.evaluate('__log'))==n)
    ok('ไม่มีอะไรทับตัวเล่น '+tv.evaluate(OVER),tv.evaluate(OVER)=='');ok('จัดวางไม่ล้นไม่ซ้อน '+tv.evaluate(LAY),tv.evaluate(LAY)=='')
    x=tv.evaluate("(()=>{const d=new Date(Date.now());return [document.querySelector('#ckt').textContent,document.querySelector('#ckd').textContent,document.querySelector('#cks h1').textContent,document.querySelectorAll('#ckr li').length]})()");print(x)
    want=datetime.datetime.fromtimestamp(time.time()+off/1000);t=int(x[0][:2])*3600+int(x[0][3:5])*60+int(x[0][5:7]);print(want);ok('เวลาตรงกับเวลาจริง',abs(t-(want.hour*3600+want.minute*60+want.second))<=2 and '31' in x[1] and '2569' in x[1]);ok('ชื่อเพลงและคิวครบ',x[2]==ST(tv)['now']['title'] and x[3]==6)
    w1=tv.evaluate(WAVE);tv.wait_for_timeout(300);w2=tv.evaluate(WAVE);ok('คลื่นขยับตอนเพลงเล่น',w1[0]>2000 and w1[1]!=w2[1]);shot(tv,'clock');c.wait_for_timeout(3000);shot(c,'app')
    f=next(x for x in c.frames if 'watch=1' in x.url);ok('ช่องดูจอเห็นนาฬิกาด้วย',f.is_visible('#clock') and f.inner_text('#cks h1')==x[2]);ok('ปุ่มบอกหน้าที่ใช้อยู่',c.get_attribute('#monbig .faces [data-f=clock]','aria-pressed')=='true')
    P(c,'/api/ctl',{'do':'play','on':False});tv.wait_for_timeout(1800);w1=tv.evaluate(WAVE);tv.wait_for_timeout(300);w2=tv.evaluate(WAVE);ok('หยุดเพลงแล้วคลื่นนิ่ง',w1==w2);P(c,'/api/ctl',{'do':'play','on':True});tv.wait_for_timeout(500)
    n=len(tv.evaluate('__log'));P(c,'/api/ctl',{'do':'next'});tv.wait_for_timeout(4500);ok('ข้ามเพลงแล้วชื่อเปลี่ยน',tv.inner_text('#cks h1')==ST(tv)['now']['title']!=x[2] and tv.evaluate('__p.s')==1 and len(tv.evaluate('__log'))==n+1)
    P(c,'/api/ctl',{'do':'say','text':'อาหารมาแล้ว'});tv.wait_for_timeout(500);ok('ข้อความยังขึ้นทับหน้าได้',tv.is_visible('#say'));tv.wait_for_selector('#say',state='hidden',timeout=20000)
    # ---- ขนาดจอต่าง ๆ
    tv.evaluate('document.exitFullscreen().catch(()=>{})');tv.wait_for_timeout(600)
    for w,h2 in [(1920,1080),(1366,768),(1280,720),(1024,768)]: tv.set_viewport_size({'width':w,'height':h2});tv.wait_for_timeout(600);x=tv.evaluate(LAY)+tv.evaluate(OVER);ok(f'จอ {w}x{h2} {x}',x=='');shot(tv,f'{w}')
    tv.set_viewport_size({'width':1600,'height':900})
    # ---- วงล้อและเที่ยงคืนมาก่อนนาฬิกา แล้วกลับเอง
    P(c,'/api/wheel/set',{'do':'spin','text':'what'});tv.wait_for_timeout(1200);ok('วงล้อขึ้นแทน',tv.is_visible('#wheel') and not tv.is_visible('#clock'));P(c,'/api/wheel/set',{'do':'close'});tv.wait_for_timeout(1200);ok('ปิดวงล้อแล้วกลับนาฬิกา',tv.is_visible('#clock') and not tv.is_visible('#wheel') and tv.evaluate(OVER)=='')
    P(c,'/api/ctl',{'do':'eveTry'});tv.wait_for_timeout(1500);ok('นับถอยหลังขึ้นแทน',tv.is_visible('#eve') and not tv.is_visible('#clock'));tv.evaluate("import('/assets/eve.js').then(m=>import('/assets/app.js').then(a=>{const T=a.live.st.eve.at;window.__left=()=>T-m.now()}))")
    tv.wait_for_function('window.__left&&__left()<-1500',timeout=60000);ok('เที่ยงคืนเพลงเริ่มตามเดิม',tv.evaluate('[__p.v,__p.s,!!__p.m].join()')=='YHfvQHFZ9-U,1,false' and tv.is_visible('#eve') and tv.evaluate(OVER)=='')
    P(c,'/api/ctl',{'do':'eveStop'});tv.wait_for_timeout(5000);ok('จบแล้วกลับนาฬิกา',tv.is_visible('#clock') and not tv.is_visible('#eve') and tv.evaluate(OVER)=='')
    # ---- ปุ่มบนทีวี เปิดใหม่ และคิวว่าง
    tv.mouse.move(300,300);tv.wait_for_timeout(300);tv.click('#ckb .btn');tv.wait_for_timeout(900);ok('กลับหน้าเพลงจากทีวี',not tv.is_visible('#clock') and tv.is_visible('#title') and tv.evaluate(OVER)=='' and tv.evaluate("document.querySelector('#screen').getBoundingClientRect().width")>500);shot(tv,'song')
    tv.mouse.move(400,400);tv.wait_for_timeout(300);tv.click('#dock [aria-label="หน้านาฬิกา"]');tv.wait_for_timeout(900);ok('เปิดจากปุ่มบนทีวี',tv.is_visible('#clock'));ok('หน้าที่ไม่มีไม่รับ','face' not in str(P(c,'/api/ctl',{'do':'face','text':'x'}).get('st','')) and ST(tv)['face']=='clock')
    tv.reload();tv.wait_for_timeout(700);ok('ก่อนกดเริ่มยังเห็นปุ่มเริ่ม',tv.is_visible('#begin'));tv.click('#begin');tv.wait_for_timeout(1500);ok('เปิดทีวีใหม่ยังเป็นนาฬิกา',tv.is_visible('#clock'))
    for i in range(12):
        if not ST(tv).get('now'): break
        P(c,'/api/ctl',{'do':'next'});tv.wait_for_timeout(3600)
    print(ST(tv).get('now'));shot(tv,'late');ok('ท้ายงานยังจัดวางดี '+tv.evaluate(LAY),tv.evaluate(LAY)=='')
    # ---- มีช่องเสียงจริง คลื่นต้องมาจากเสียงนั้น
    ok('ไม่มีช่องเสียงใช้คลื่นจำลอง',tv.evaluate("document.querySelector('#ckv canvas').dataset.real||''")=='');P(c,'/api/add',{'vid':'demoSong003'});tv.wait_for_timeout(500);tv.close()
    b2=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--autoplay-policy=no-user-gesture-required','--use-fake-device-for-media-stream','--use-fake-ui-for-media-stream']);c2=b2.new_context(viewport={'width':1600,'height':900},locale='th-TH');c2.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));tv=c2.new_page();tv.on('pageerror',lambda e:errs.append(str(e)));tv.goto(L+'/tv');tv.wait_for_timeout(700);tv.click('#begin');tv.wait_for_timeout(1500)
    tv.mouse.move(500,500);tv.wait_for_timeout(300);tv.click('#ckb .btn:nth-child(2)');tv.wait_for_selector('#opts[open]');tv.wait_for_timeout(800);tv.select_option('#mic',index=1);tv.wait_for_timeout(500);tv.keyboard.press('Escape');tv.wait_for_function("document.querySelector('#ckv canvas').dataset.real==='1'",timeout=15000);ok('เลือกช่องเสียงแล้วคลื่นใช้เสียงจริง',tv.is_visible('#clock') and tv.evaluate(OVER)=='');tv.wait_for_timeout(1000);shot(tv,'real2')
    ph=page(390,844,'/control',has_touch=True,is_mobile=True);ph.click('#nav [data-k=ppl]');ph.wait_for_timeout(600);ph.click('#facebox [data-f=song]');ph.wait_for_timeout(1000);ok('มือถือสลับหน้าได้',not tv.is_visible('#clock') and ph.evaluate('document.documentElement.scrollWidth<=innerWidth'));shot(ph,'phone')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
