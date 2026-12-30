# เที่ยงคืนปีใหม่: จำลองนาฬิกาให้ข้ามปีจริง หน้าเต็มจอ เพลงเริ่มตรงเวลา เพลงเดิมกลับมา ซ้อม คลิปเสีย และจอโหลดใหม่กลางทาง
import subprocess,os,shutil,time,sys,base64,io,datetime,json,urllib.request
from playwright.sync_api import sync_playwright
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';lg=open('/tmp/kq.log','w');L='http://localhost:8080';F=[0];a=None
def boot(sec,keep=False): # เปิดโปรแกรมโดยให้เหลือ sec วินาทีจะเที่ยงคืนสิ้นปี
    global a
    if a: a.terminate();a.wait()
    if not keep: shutil.rmtree('/tmp/kqd',ignore_errors=True)
    t=datetime.datetime(2027,1,1).timestamp()-sec;off=int((t-time.time())*1000)
    a=subprocess.Popen(['/tmp/kq'],env=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*',KQ_CLOCK=str(off)),stdout=lg,stderr=lg);time.sleep(1.3);return off
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/v_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=60);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
OVER="(()=>{const r=document.querySelector('#screen').getBoundingClientRect(),v=document.querySelector('#video');for(let i=1;i<8;i++)for(let j=1;j<8;j++){const e=document.elementFromPoint(r.left+r.width*i/8,r.top+r.height*j/8);if(!v.contains(e))return e?.id||e?.className||'?'}return r.width>=200&&r.height>=200&&r.right<=innerWidth&&r.bottom<=innerHeight?'':'size '+[r.left,r.top,r.width,r.height]})()"
LOG="""(()=>{const T=()=>performance.now(),P=YT.Player.prototype;window.__ev=[];const o=P.set;P.set=function(s){__ev.push([this.v,s,!!this.m,Math.round(window.__left?.()??0)]);return o.call(this,s)}})()"""
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--autoplay-policy=no-user-gesture-required']);errs=[]
    def page(w,h,url):
        c=b.new_context(viewport={'width':w,'height':h},locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+url);p.wait_for_timeout(700);return p
    P=lambda p,u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    ST=lambda p:p.evaluate('import("/assets/app.js").then(m=>m.live.st)');PH=lambda p:p.evaluate("document.querySelector('#eve').hidden?'':document.querySelector('#eve').dataset.p")
    def left(p): return p.evaluate("import('/assets/eve.js').then(m=>import('/assets/app.js').then(a=>a.live.st.eve.at-m.now()))")
    def until(p,ms): p.wait_for_function("ms=>window.__left&&__left()<=ms",arg=ms,timeout=60000,polling=20)
    def track(p): p.evaluate("Promise.all([import('/assets/eve.js'),import('/assets/app.js')]).then(([m,a])=>{const T=a.live.st.eve.at;window.__left=()=>T-m.now()})");p.evaluate(LOG)
    # ---- ข้ามเที่ยงคืนจริง
    boot(72);tv=page(1600,900,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c=page(1440,860,'/control?app=1')
    for v in('demoSong000','demoSong001'): P(c,'/api/add',{'vid':v})
    c.wait_for_timeout(1500);track(tv);x=ST(c)['now'];print(x,ST(c)['eve'],left(tv));ok('ก่อนหนึ่งนาทีหน้าปกติยังอยู่',PH(tv)=='' and left(tv)>60000)
    c.click('#nav [data-k=home]');c.wait_for_timeout(500);t=c.inner_text('#v-home .evecard');ok('แอปบอกเพลงและจอพร้อม','พรปีใหม่' in t and 'หนึ่งนาทีก่อน' in t);shot(c,'card')
    until(tv,58500);tv.wait_for_timeout(1200);ok('หนึ่งนาทีสุดท้ายขึ้นเต็มจอเอง เพลงเดิมยังเล่น',PH(tv)=='wait' and tv.evaluate('__p.s')==1 and tv.evaluate('__p.v')=='demoSong000');v=tv.evaluate(OVER);print(v);ok('ไม่มีอะไรทับวิดีโอ',v=='');shot(tv,'wait')
    until(tv,17000);vol=tv.evaluate('__p.vol');ok('เบาเพลงลงก่อนพัก '+str(vol),0<vol<90)
    until(tv,13500);s=ST(tv);print(s['now'],s['queue'],tv.evaluate('[__p.v,__p.s,__p.t,!!__p.m]'))
    ok('โหลดเพลงเที่ยงคืนรอแบบเงียบ',s['eve']['arm'] and tv.evaluate('__p.v')=='YHfvQHFZ9-U' and tv.evaluate('__p.s')==2 and tv.evaluate('__p.t')<.1 and tv.evaluate('!!__p.m'));ok('เพลงที่ร้องค้างอยู่หัวคิว',[q['vid'] for q in s['queue']]==['demoSong000','demoSong001'] and s['queue'][0]['from']>30)
    r=P(c,'/api/ctl',{'do':'next'});ok('กดข้ามระหว่างนับไม่ได้','error' in r)
    HR=lambda:tv.evaluate("import('/assets/eve.js').then(m=>({at:m.heard.at,want:15-__left()/1000,booms:m.heard.booms,bursts:m.heard.bursts,ready:m.heard.ready}))")
    x=HR();print(x);ok('ดนตรีนับถอยหลังเล่นตรงเวลา',x['ready'] and x['at']>0 and abs(x['at']-x['want'])<.12 and x['booms']==0)
    until(tv,6600);ok('สิบวินาทีสุดท้าย',PH(tv)=='ten' and tv.inner_text('#even')=='7');v=tv.evaluate(OVER);print(v);ok('สิบวินาทีสุดท้ายไม่ทับวิดีโอ',v=='');shot(tv,'ten')
    until(tv,2700);shot(tv,'three');until(tv,300);ok('ยังไม่เล่นก่อนเวลา',tv.evaluate('__p.s')==2);until(tv,-900);ev=[e for e in tv.evaluate('__ev') if e[0]=='YHfvQHFZ9-U'];print(ev)
    go=[e for e in ev if e[1]==1][-1];ok(f'เพลงเริ่มตรงเที่ยงคืน ห่าง {-go[3]} มิลลิวินาที',-400<go[3]<=20 and not tv.evaluate('!!__p.m') and tv.evaluate('__p.vol')==100);shot(tv,'go')
    x=HR();print(x);ok('เสียงกระหึ่มตรงเที่ยงคืน',abs(x['at']-x['want'])<.12)
    tv.wait_for_timeout(1500);s=ST(tv);ok('ขึ้นคำอวยพร',PH(tv)=='go' and tv.inner_text('#even')=='2570' and 'สวัสดีปีใหม่' in tv.inner_text('#eveh') and s['eve']['live']);v=tv.evaluate(OVER);print(v);ok('พลุไม่ทับวิดีโอ',v=='');shot(tv,'party')
    fps=tv.evaluate("new Promise(r=>{let n=0,t=performance.now();const f=()=>{n++;performance.now()-t>2000?r(n/2):requestAnimationFrame(f)};f()})");print('fps',fps);shot(tv,'party2')
    x=HR();print(x);ok('พลุทุกลูกมีเสียง',x['booms']>=6 and x['booms']==x['bursts']);tv.wait_for_timeout(600);ok('ดนตรีนับจบเอง ไม่ค้างใต้เพลง',HR()['at']==-1)
    tv.evaluate('__p.t=196');tv.wait_for_function('__p.v==="demoSong000"',timeout=15000);tv.wait_for_timeout(1200);s=ST(tv);print(tv.evaluate('__log'),s['now'],s['eve']);ok('จบแล้วร้องต่อจากจุดเดิม',s['now']['vid']=='demoSong000' and tv.evaluate('__p.t')>30 and tv.evaluate('__p.s')==1 and PH(tv)=='' and [q['vid'] for q in s['queue']]==['demoSong001']);shot(tv,'after')
    # ---- ซ้อม เปิดปิดด้วยมือ คลิปเสีย และหยุดกลางทาง
    boot(7200);tv.close();tv=page(1280,720,'/tv');tv.click('#begin');tv.wait_for_timeout(900);c.close();c=page(1440,860,'/control?app=1');P(c,'/api/add',{'vid':'demoSong001'});c.wait_for_timeout(1500);c.click('#nav [data-k=home]')
    c.click('#v-home .eveshow');tv.wait_for_timeout(1500);print(tv.inner_text('#even'));ok('เปิดหน้านับถอยหลังล่วงหน้าได้',PH(tv)=='wait' and tv.inner_text('#even').startswith('01:59') and tv.evaluate('__p.s')==1 and tv.evaluate(OVER)=='');shot(tv,'early')
    tv.mouse.move(300,300);tv.click('#eveb .btn:text-is("กลับหน้าปกติ")');tv.wait_for_timeout(700);ok('ปิดจากจอทีวีได้ เพลงไม่สะดุด',PH(tv)=='' and tv.evaluate('__p.s')==1)
    c.click('#v-home .evecard .btn:text-is("เปลี่ยนเพลง")');c.wait_for_timeout(600);shot(c,'songs');ok('มีเพลงปีใหม่ให้เลือก',c.locator('#evl .pick').count()==15);c.click('#evl .pick:has-text("Happy New Year"):has-text("ABBA")');c.wait_for_timeout(600);ok('เปลี่ยนเพลงได้','ABBA' in c.inner_text('#v-home .evesong'))
    tv.evaluate("window.__bad='3Uo0JAUWijM'");c.click('#v-home .evetry');tv.wait_for_timeout(1500);track(tv);ok('ซ้อมขึ้นจอทันที',PH(tv)=='wait' and 'กำลังซ้อม' in tv.inner_text('#eves'));until(tv,11500);s=ST(tv);print(s['now']);ok('คลิปเสียเปลี่ยนเพลงให้ก่อนเที่ยงคืน',s['now']['vid']=='YHfvQHFZ9-U' and s['eve']['arm'] and tv.evaluate('[__p.v,__p.s].join()')=='YHfvQHFZ9-U,2')
    until(tv,-1500);ok('ซ้อมแล้วเพลงเริ่มและขึ้นปี 2570',PH(tv)=='go' and tv.inner_text('#even')=='2570' and tv.evaluate('[__p.v,__p.s,!!__p.m].join()')=='YHfvQHFZ9-U,1,false');c.wait_for_timeout(300);shot(tv,'try720')
    c.click('#v-home .evetry');tv.wait_for_timeout(1500);s=ST(tv);print(s['now'],s['eve']);x=HR();ok('พลุตอนซ้อมมีเสียงทุกลูก',x['booms']>=6 and x['booms']==x['bursts']);ok('หยุดซ้อมแล้วเสียงหยุดด้วย',HR()['at']==-1);ok('หยุดซ้อมแล้วเพลงเดิมกลับมา ของจริงยังตั้งอยู่',s['now']['vid']=='demoSong001' and tv.evaluate('__p.v')=='demoSong001' and tv.evaluate('__p.s')==1 and not s['eve']['try'] and s['eve']['at']>0 and PH(tv)=='')
    # ---- จอทีวีโหลดใหม่และโปรแกรมเปิดใหม่ตอนใกล้เที่ยงคืน
    boot(24,True);tv.wait_for_timeout(3500);tv.reload();tv.wait_for_timeout(2500);track(tv);print(left(tv));ok('โหลดหน้าใหม่แล้วเริ่มต่อเอง',tv.evaluate('kqOn()') and PH(tv)=='wait')
    until(tv,12500);boot(12,True);tv.wait_for_timeout(2500);track(tv);s=ST(tv);print(s['now'],s['eve'],left(tv));ok('โปรแกรมเปิดใหม่กลางการนับ ยังรออยู่',s['eve']['arm'] and s['now']['byId']=='nye' and tv.evaluate('__p.s')==2);until(tv,-1200);print(tv.evaluate('[__p.v,__p.s,!!__p.m].join()'));ok('ยังเริ่มเพลงที่เลือกเองตอนเที่ยงคืน',PH(tv)=='go' and tv.evaluate('[__p.v,__p.s,!!__p.m].join()')=='3Uo0JAUWijM,1,false')
    ok('ไม่มีเพลงหาย',[q['vid'] for q in ST(tv)['queue']]==['demoSong001'])
    # ---- ไม่มีจอทีวี เล่นในแอปอย่างเดียวก็เริ่มเพลงให้
    tv.close();c.close();boot(27);c=page(1440,860,'/control?app=1');P(c,'/api/add',{'vid':'demoSong002'});c.wait_for_timeout(2500);f=c.frame(url=lambda u:'mini=1' in u);ok('แอปเล่นเองได้',f.evaluate('kqOn()'));c.wait_for_function("document.querySelector('.nye:not([hidden]) p')",timeout=5000);c.wait_for_timeout(max(0,int(left(c))+1500));ok('เล่นในแอปอย่างเดียวก็เริ่มเพลงเที่ยงคืน',f.evaluate('[__p.v,__p.s,!!__p.m].join()')=='YHfvQHFZ9-U,1,false');shot(c,'app')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
