# เน็ตช้าและเน็ตหลุด: ย่อวิดีโอ เล่นเพลงสำรองในเครื่อง กลับมาจุดเดิม คิวไม่หาย และเที่ยงคืนยังทำงาน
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
    import wave,math,struct,urllib.request
    def wav(n,sec,f):
        w=wave.open(n,'wb');w.setparams((1,2,8000,0,'NONE',''));w.writeframes(b''.join(struct.pack('<h',int(6000*math.sin(i*f*6.283/8000))) for i in range(8000*sec)));w.close()
    wav('/tmp/เพลงสำรองหนึ่ง.wav',9,440);wav('/tmp/เพลงสำรองสอง.wav',9,550);open('/tmp/x.txt','w').write('x')
    net=lambda on:urllib.request.build_opener(urllib.request.ProxyHandler({})).open(B+('/net' if on else '/net?off=1')).read()
    KEEP=lambda v:[tv.evaluate('v=>{window.__stall=v}',v),net(not v)]
    SP=lambda:tv.evaluate('kqSpare()');NK=lambda:(ST(tv).get('net') or {}).get('kind','')
    def till(f,sec):
        t=time.time()
        while time.time()-t<sec:
            if f(): return time.time()-t
            tv.wait_for_timeout(200)
        return None
    tv=page(1600,900,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c=page(1440,900,'/control?app=1')
    for i in range(4): P(c,'/api/add',{'vid':f'demoSong00{i}'})
    tv.wait_for_timeout(4000);c.click('#nav [data-k=ppl]');c.wait_for_timeout(500);shot(c,'card')
    W=lambda:tv.evaluate("(()=>{const r=document.querySelector('#screen').getBoundingClientRect();return [r.width,r.height]})()");w0=W();print(w0);Z=lambda:tv.evaluate("(()=>{const e=document.querySelector('#screen').firstElementChild,r=e.getBoundingClientRect(),q=document.querySelector('#screen').getBoundingClientRect();return [e.offsetWidth,e.offsetHeight,Math.abs(r.width-q.width)<4&&Math.abs(r.height-q.height)<4]})()")
    # ---- ค้างสั้น ๆ แล้วกลับมาเอง ค้างสองครั้งย่อวิดีโอให้
    n=len(tv.evaluate('__log'));KEEP(True);net(True);x=till(lambda:NK()=='slow',9);print('slow',x);ok('ค้างแล้วบอกบนจอ',x and 'เน็ตช้า' in tv.inner_text('#artist') and 'เน็ตช้า' in c.inner_text('#by'));KEEP(False);ok('หายค้างแล้วข้อความหายเอง',till(lambda:NK()=='',8) and tv.evaluate('__p.s')==1 and len(tv.evaluate('__log'))==n and not ST(tv)['slow'])
    KEEP(True);net(True);x=till(lambda:ST(tv)['slow'],9);tv.wait_for_timeout(900);print(W(),Z());ok('ค้างครั้งที่สองลดความละเอียดเอง ขนาดเท่าเดิม',x and W()==w0 and Z()[1]<=271 and Z()[2] and tv.evaluate(OVER)=='');KEEP(False);tv.wait_for_timeout(4000);shot(tv,'small')
    c.click('#netcard .sw');tv.wait_for_timeout(900);ok('ปิดประหยัดเน็ตเองได้',ST(tv)['saver']=='off' and W()==w0 and abs(Z()[1]-w0[1])<3)
    P(c,'/api/ctl',{'do':'saver','on':True});P(c,'/api/ctl',{'do':'face','text':'clock'});tv.wait_for_timeout(900);print(W(),Z());ok('หน้านาฬิกาไม่มีอะไรทับ',Z()[2] and Z()[1]<=271 and tv.evaluate(OVER)=='');P(c,'/api/ctl',{'do':'face','text':''})
    # ---- จอ 4K ตัวเล่นไม่เกิน 720 และลดเอฟเฟกต์
    big=b.new_context(viewport={'width':1920,'height':1080},device_scale_factor=2,locale='th-TH');big.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));T0=tv;tv=big.new_page();tv.on('pageerror',lambda e:errs.append(str(e)));tv.goto(L+'/tv');tv.wait_for_timeout(700);P(c,'/api/ctl',{'do':'saver','on':False});tv.click('#begin');tv.wait_for_timeout(5000);z=Z();print('4k',W(),z);ok('จอ 4K ตัวเล่นไม่เกิน 720 จุดจริง',z[1]<=361 and z[2] and W()[1]>400 and tv.evaluate(OVER)=='')
    PX="(()=>{const c=document.querySelector('.sky');return c.toDataURL().length+c.toDataURL().slice(-900)})()"
    P(c,'/api/ctl',{'do':'lite','on':True});tv.wait_for_timeout(1500);a1=tv.evaluate(PX);tv.wait_for_timeout(1000);ok('ลดเอฟเฟกต์แล้วพื้นหลังนิ่ง เพลงเล่นต่อ',a1==tv.evaluate(PX) and tv.evaluate('__p.s')==1 and not tv.is_visible('#glow'));shot(tv,'lite')
    c.wait_for_timeout(3000);t=c.inner_text('#vidinfo');print(t);ok('บอกตัวเลขจากจอทีวี','ภาพต่อวินาที' in t and 'ลดเอฟเฟกต์อยู่' in t);shot(c,'vidinfo');P(c,'/api/ctl',{'do':'lite','on':False});tv.wait_for_timeout(1200);a1=tv.evaluate(PX);tv.wait_for_timeout(700);ok('ปิดแล้วขยับเหมือนเดิม',a1!=tv.evaluate(PX))
    tv.close();tv=T0;tv.click('#begin');tv.wait_for_timeout(1500);P(c,'/api/ctl',{'do':'saver','on':True});tv.wait_for_timeout(3000)
    # ---- เปลี่ยนตัวเล่นกลางเพลง
    k0=ST(tv)['now']['key'];q0=tv.evaluate('__p.t');P(c,'/api/ctl',{'do':'host','on':True});tv.wait_for_timeout(2500);x=tv.evaluate('[__p.host,__p.s,__p.t,document.querySelectorAll("#screen>*").length]');print(q0,x);ok('เปลี่ยนตัวเล่นแล้วเล่นต่อจุดเดิม','nocookie' in x[0] and x[1]==1 and q0-1<x[2]<q0+6 and x[3]==1 and ST(tv)['now']['key']==k0 and tv.evaluate(OVER)=='');P(c,'/api/ctl',{'do':'host','on':False});tv.wait_for_timeout(2500);ok('เปลี่ยนกลับได้',tv.evaluate('[__p.host,__p.s].join()')==',1')
    # ---- เพลงสำรอง
    c.set_input_files('#sparef',['/tmp/เพลงสำรองหนึ่ง.wav','/tmp/เพลงสำรองสอง.wav','/tmp/x.txt']);c.wait_for_function("document.querySelectorAll('.sparei').length===2",timeout=8000);ok('เพิ่มไฟล์ได้ ไฟล์อื่นไม่รับ',ST(tv)['spareN']==2 and 'เพลงสำรองหนึ่ง' in c.inner_text('#sparel'));shot(c,'list')
    s0=ST(tv);p0=tv.evaluate('__p.t');KEEP(True);x=till(lambda:SP()['kind']=='spare' and SP()['t']>.3,12);print('spare',x,SP());ok('เน็ตหลุดแล้วเพลงสำรองเล่นเอง',x and x<9 and not SP()['paused']);tv.wait_for_timeout(700);s1=ST(tv);ok('คิวและเพลงเดิมอยู่ครบ',s1['now']['key']==s0['now']['key'] and [q['key'] for q in s1['queue']]==[q['key'] for q in s0['queue']] and s1['playing']);ok('จอบอกชื่อเพลงสำรอง','เพลงสำรอง' in tv.inner_text('#title') and 'รออยู่' in tv.inner_text('#artist') and tv.evaluate(OVER)=='' and 'เพลงสำรอง' in c.inner_text('#by'));shot(tv,'spare');shot(c,'spareapp')
    P(c,'/api/ctl',{'do':'volume','value':40});tv.wait_for_timeout(500);ok('ปรับเสียงเพลงสำรองได้',abs(SP()['vol']-.4)<.02);P(c,'/api/ctl',{'do':'play','on':False});tv.wait_for_timeout(600);t=SP()['t'];tv.wait_for_timeout(600);ok('หยุดเพลงสำรองได้',SP()['paused'] and SP()['t']==t);P(c,'/api/ctl',{'do':'play','on':True});tv.wait_for_timeout(600);ok('เล่นต่อได้',not SP()['paused'])
    was=SP()['src'];x=till(lambda:SP()['src'] not in ('',was),14);ok('ยังหลุดอยู่ เล่นเพลงสำรองถัดไป',x and SP()['kind']=='spare')
    KEEP(False);x=till(lambda:SP()['kind']=='' and tv.evaluate('__p.s')==1,16);tv.wait_for_timeout(500);p1=tv.evaluate('__p.t');print('back',x,p0,p1);ok('เน็ตกลับมา เล่นเพลงเดิมต่อจากจุดเดิม',x and ST(tv)['now']['key']==s0['now']['key'] and p0-1<=p1<=p0+4 and not NK() and SP()['paused'])
    P(c,'/api/ctl',{'do':'volume','value':100});c.click('#sparego');tv.wait_for_timeout(1500);ok('สั่งเพลงสำรองเองได้',SP()['kind']=='spare' and tv.evaluate('__p.s')==2);c.click('#sparego');tv.wait_for_timeout(1500);ok('กดกลับไปเพลงในคิวได้',SP()['kind']=='' and tv.evaluate('__p.s')==1 and p1-1<=tv.evaluate('__p.t')<=p1+6)
    KEEP(True);till(lambda:SP()['kind']=='spare',12);P(c,'/api/ctl',{'do':'next'});tv.wait_for_timeout(1500);ok('ข้ามเพลงระหว่างเน็ตหลุดได้',ST(tv)['now']['key']==s0['queue'][0]['key'] and SP()['kind']=='');x=till(lambda:SP()['kind']=='spare',12);ok('แล้วเล่นเพลงสำรองต่อ',x)
    # ---- คลิปแจ้งผิดพลาดเพราะเน็ตหลุด ต้องไม่ทิ้งเพลง
    k=ST(tv)['now']['key'];tv.evaluate("__p.o.events.onError({data:5})");tv.wait_for_timeout(700);ok('เน็ตหลุดไม่ทิ้งเพลงในคิว',ST(tv)['now']['key']==k)
    # ---- เที่ยงคืนตอนเน็ตหลุด
    P(c,'/api/ctl',{'do':'eveTry'});tv.wait_for_timeout(1200);tv.evaluate("import('/assets/eve.js').then(m=>import('/assets/app.js').then(a=>{const T=a.live.st.eve.at;window.__left=()=>T-m.now()}))");tv.wait_for_function('window.__left&&__left()<8000',timeout=40000);ok('นับถอยหลังมีเสียงแม้เน็ตหลุด',tv.is_visible('#eve') and tv.evaluate("import('/assets/eve.js').then(m=>m.heard.at)")>5 and SP()['kind']=='');k2=ST(tv)['now']['vid']
    tv.wait_for_function('__left()<0',timeout=20000);x=till(lambda:SP()['kind']=='tune' and SP()['t']>.1,8);late=-tv.evaluate('__left()');print('tune',x,late,SP(),k2);ok(f'เที่ยงคืนเพลงสำรองเริ่มเอง ช้าไป {int(late)} มิลลิวินาที',x and late<3500 and 'syne' in SP()['src'] and not SP()['paused']);tv.wait_for_timeout(1200);ok('พลุและคำอวยพรขึ้น',tv.inner_text('#eveh')=='สวัสดีปีใหม่' and tv.evaluate("import('/assets/eve.js').then(m=>m.heard.booms)")>3 and 'Auld' in tv.inner_text('#evev') and tv.evaluate(OVER)=='');shot(tv,'midnight')
    P(c,'/api/ctl',{'do':'eveStop'});tv.wait_for_timeout(1500);ok('จบแล้วเพลงเดิมยังอยู่',ST(tv)['now']['key']==k and SP()['kind']!='tune')
    # ---- ใช้ไฟล์ของตัวเองแทน แล้วเน็ตค้างหลังเพลงเที่ยงคืนเริ่มแล้ว
    KEEP(False);tv.wait_for_timeout(1500);c.click('.sparei:first-child .btn');P(c,'/api/ctl',{'do':'eveTry'});tv.wait_for_timeout(1200);tv.evaluate("import('/assets/eve.js').then(m=>import('/assets/app.js').then(a=>{const T=a.live.st.eve.at;window.__left=()=>T-m.now()}))");tv.wait_for_function('window.__left&&__left()<-1500',timeout=50000);ok('เน็ตปกติเพลงเที่ยงคืนเดิมเล่น',tv.evaluate('[__p.v,__p.s,!!__p.m].join()')=='YHfvQHFZ9-U,1,false' and SP()['kind']=='');KEEP(True);x=till(lambda:SP()['kind']=='tune',9);tv.wait_for_timeout(500);print(SP());ok('ค้างกลางเพลงเที่ยงคืน ใช้ไฟล์ที่เลือกไว้',x and '/spare/' in SP()['src']);P(c,'/api/ctl',{'do':'eveStop'});tv.wait_for_timeout(1000)
    # ---- เปิดจอทีวีตอนไม่มีเน็ตเลย ตัวเล่น YouTube โหลดไม่ได้
    tv.close();net(False);cx=b.new_context(viewport={'width':1600,'height':900},locale='th-TH');off2={'v':True}
    cx.route('https://www.youtube.com/iframe_api',lambda r:r.abort() if off2['v'] else r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));tv=cx.new_page();tv.on('pageerror',lambda e:errs.append(str(e)));tv.goto(L+'/tv');tv.wait_for_timeout(700);tv.click('#begin');x=till(lambda:SP()['kind']=='spare' and SP()['t']>.2,20);print('no yt',x);ok('เปิดจอตอนไม่มีเน็ตก็มีเพลง',x);shot(tv,'offline')
    off2['v']=False;net(True);x=till(lambda:tv.evaluate('window.__p?__p.s:-9')==1 and SP()['kind']=='',25);ok('เน็ตมาแล้วเล่นเพลงในคิวเอง',x and tv.evaluate('__p.v')==ST(tv)['now']['vid'])
    for i in range(2): c.click('.sparei:first-child .btn:last-child');c.wait_for_timeout(500)
    ok('ลบไฟล์ได้',ST(tv)['spareN']==0 and os.listdir('/tmp/kqd/spare')==[])
    ph=page(390,844,'/control',has_touch=True,is_mobile=True);ph.click('#nav [data-k=ppl]');ph.wait_for_timeout(600);ph.locator('#netcard').scroll_into_view_if_needed();ph.wait_for_timeout(300);ok('มือถือไม่ล้น',ph.evaluate('document.documentElement.scrollWidth<=innerWidth') and ph.is_visible('#netcard'));shot(ph,'phone')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
