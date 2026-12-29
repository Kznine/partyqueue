import subprocess,os,shutil,time,json,sys,re,glob
from playwright.sync_api import sync_playwright
for d in('/tmp/kqd','/tmp/prof','/tmp/inst'): shutil.rmtree(d,ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900'
E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
os.makedirs('/tmp/inst');shutil.copy('/tmp/kq','/tmp/inst/kq');lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2)
F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n);F[0]+=not c
L='http://localhost:8080';X=open('/tmp/eid').read()
try:
  with sync_playwright() as pw:
    ext='/tmp/inst/PartyQueue-Chrome';ok('วางไฟล์ส่วนขยายข้างโปรแกรม',len(os.listdir(ext))==8 and os.path.getsize(ext+'/manifest.json')>200)
    c=pw.chromium.launch_persistent_context('/tmp/prof',channel='chromium',headless=True,args=['--no-proxy-server','--no-sandbox','--disable-extensions-except='+ext,'--load-extension='+ext],viewport={'width':1440,'height':900},locale='th-TH')
    c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'))
    c.route(re.compile(r'https://www\.youtube\.com/(watch|playlist).*'),lambda r:r.fulfill(body='<title>(3) เพลงทดสอบ - YouTube</title><h1>YouTube จำลอง</h1>',content_type='text/html; charset=utf-8'))
    errs=[]
    def pg(u,w=1440,h=900):
        p=c.new_page();p.set_viewport_size({'width':w,'height':h});p.on('pageerror',lambda e:errs.append(str(e)));p.on('console',lambda e:errs.append(e.text) if e.type=='error' else None);p.goto(u);return p
    ct=pg(L+'/control');P=lambda p,u,d:p.evaluate('async([u,d])=>{const r=await fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)});return [r.status,await r.json()]}',[u,d])
    P(ct,'/api/settings/set',{'do':'key','value':'GOODKEY'});ST=lambda:ct.evaluate('import("/assets/app.js").then(m=>m.live.st)');C=lambda d,**k:P(ct,'/api/ctl',dict(do=d,**k));T=lambda:[s['vid'] for s in ST()['queue']]
    tv=pg(L+'/tv',1280,720);tv.click('#begin');tv.wait_for_timeout(300);C('auto',on=False)
    # ส่วนขยาย
    w=c.service_workers[0] if c.service_workers else c.wait_for_event('serviceworker');ok('รหัสส่วนขยายตรงกับที่โปรแกรมยอมรับ',X in w.url)
    A=lambda js:w.evaluate(js)
    ok('ส่งคลิปเข้าคิวจากส่วนขยาย',A("addClip('https://www.youtube.com/watch?v=demoSong000&t=9',false)"));A("addClip('https://youtu.be/demoSong001',false)");A("addClip('https://www.youtube.com/shorts/demoSong002',false)");A("addClip('https://www.youtube.com/watch?v=demoSong003',true)");ct.wait_for_timeout(500)
    ok('ลำดับถูก เล่นถัดไปอยู่หน้า',ST()['now']['vid']=='demoSong000' and T()==['demoSong003','demoSong001','demoSong002'])
    A("send('/api/ctl',{do:'toggle'})");ct.wait_for_timeout(300);ok('ปุ่มลัดหยุด',not ST()['playing']);A("send('/api/ctl',{do:'toggle'})")
    r=subprocess.run(['curl','-s','-o','/dev/null','-w','%{http_code}','--noproxy','*','-H','Origin: chrome-extension://aaaa','-H','Content-Type: application/json','-d','{"do":"next"}',L+'/api/ctl'],capture_output=True,text=True).stdout;ok('ส่วนขยายอื่นสั่งไม่ได้ '+r,r=='403')
    r=subprocess.run(['curl','-s','-o','/dev/null','-w','%{http_code}','--noproxy','*','-H','Origin: chrome-extension://'+X,'-H','Cf-Ray: x','-H','Content-Type: application/json','-d','{"do":"next"}',L+'/api/ctl'],capture_output=True,text=True).stdout;ok('สวมรอยผ่านลิงก์ภายนอกไม่ได้ '+r,r in('401','403'))
    hd=subprocess.run(['curl','-sI','-X','GET','--noproxy','*',L+'/control'],capture_output=True,text=True).stdout;ok('หน้าปกติยังฝังไม่ได้','X-Frame-Options' in hd)
    # แถบข้าง
    sp=pg(f'chrome-extension://{X}/panel.html',400,900);sp.wait_for_selector('iframe',timeout=9000);fr=None
    for _ in range(40):
        fr=next((f for f in sp.frames if '/control' in f.url),None)
        if fr and fr.query_selector('#app:not([hidden])'): break
        sp.wait_for_timeout(200)
    ok('แถบข้างเปิดหน้าควบคุมได้ในส่วนขยาย',bool(fr and fr.query_selector('#app:not([hidden])')));sp.wait_for_timeout(1300);ok('แถบข้างเห็นคิวและสั่งได้','3' in fr.inner_text('#qn'))
    fr.click('#keys .go');sp.wait_for_timeout(400);ok('สั่งหยุดจากแถบข้าง',not ST()['playing']);fr.click('#keys .go')
    sp.evaluate("document.querySelector('iframe').contentWindow.postMessage({kq:'clip',vid:'demoSong004',title:'เพลงที่เปิดอยู่ใน YouTube',list:'PLdemo1234567'},'*')");sp.wait_for_timeout(700);sp.screenshot(path='/tmp/c_panel.png')
    fr.click('#clip .btn >> nth=0');sp.wait_for_timeout(500);ok('ปุ่มเพิ่มคลิปที่เปิดอยู่','demoSong004' in T())
    ov=lambda f:f.evaluate("[...document.querySelectorAll('button,.btn,input,h2')].filter(e=>e.offsetParent&&(r=>r.width&&(r.right>innerWidth+1||r.left<-1))(e.getBoundingClientRect())).filter(e=>!e.closest('.rail,.album')).map(e=>e.outerHTML.slice(0,90))")
    ok('แถบข้างไม่ล้น '+str(ov(fr)[:2]),not ov(fr))
    sp.set_viewport_size({'width':330,'height':760});sp.wait_for_timeout(500);ok('แคบสุดไม่ล้น '+str(ov(fr)[:2]),not ov(fr));sp.screenshot(path='/tmp/c_panel330.png')
    # เครื่องมือคิว
    q0=T();ct.click('#qm');ct.wait_for_timeout(600);ct.click('#clear');ct.wait_for_timeout(500);ok('ล้างคิว',T()==[]);ct.click('#undo button');ct.wait_for_timeout(500);ok('เลิกทำได้',T()==q0);ct.evaluate('document.activeElement.blur()')
    C('shuffle');ct.keyboard.press('Control+z');ct.wait_for_timeout(400);ok('Ctrl Z',T()==q0)
    ct.click('#tools button:nth-child(3)');ct.fill('#askv','งานเลี้ยง');ct.keyboard.press('Enter');ct.wait_for_selector('.album');ok('บันทึกชุดเพลง','งานเลี้ยง' in ct.inner_text('.album') and '5 เพลง' in ct.inner_text('.album'));ct.wait_for_timeout(700);ct.screenshot(path='/tmp/c_sets.png')
    C('clear');C('next');ct.wait_for_timeout(400);ct.click('.album .go');ct.wait_for_timeout(600);s=ST();ok('ใส่ทั้งชุดลงคิวและเริ่มเล่น',s['now']['vid']=='demoSong000' and len(s['queue'])==4)
    ct.click('[data-k=hist]');ct.wait_for_timeout(500);ok('ประวัติ',ct.locator('#hist .hit').count()>=1)
    # คีย์ลัด
    ct.click('[data-k=find]');ct.mouse.click(900,20);ct.evaluate('document.activeElement.blur()');pl=ST()['playing'];ct.keyboard.press('Space');ct.wait_for_timeout(400);ok('Space',ST()['playing']!=pl);ct.keyboard.press('Space');ct.keyboard.press('v');ct.wait_for_timeout(400);v=ST()['vocalOn'];ct.keyboard.press('v');ct.wait_for_timeout(400);ok('V',ST()['vocalOn']!=v)
    ct.keyboard.press('/');ok('/ ไปช่องค้นหา',ct.evaluate('document.activeElement.id')=='find');ct.keyboard.type('vn ');ct.wait_for_timeout(200);ok('พิมพ์แล้วไม่โดนคีย์ลัด',ct.input_value('#find')=='vn ');ct.fill('#find','')
    # ตั้งเวลา
    C('volume',value=60);C('stopAfter',on=True);n=ST()['now']['vid'];tv.wait_for_timeout(3000);tv.evaluate('__p.t=__p.getDuration()-.4');tv.wait_for_timeout(2500);s=ST();ok('จบเพลงแล้วหยุดตามที่ตั้ง',s['now'] is None and len(s['queue'])==4 and not s['stopAfter']);ct.wait_for_timeout(400);ct.click('#keys .go');ct.wait_for_timeout(600);ok('กดเล่นแล้วต่อคิวเดิม',ST()['now'] and len(ST()['queue'])==3)
    ct.click('#sws .tg:nth-child(5)');ct.wait_for_timeout(500);ct.click('#topt button:nth-child(3)');ct.wait_for_timeout(400);ok('ตั้ง 1 ชั่วโมง','60 นาที' in ct.inner_text('#tnow'));ct.screenshot(path='/tmp/c_timer.png');ct.keyboard.press('Escape');C('stopAt',value=0)
    ct.wait_for_timeout(3000);ct.keyboard.press('Escape');ct.hover('.queue .q:nth-child(2)');ct.wait_for_timeout(500);ct.screenshot(path='/tmp/c_main.png')
    for k in('ly','ppl','set'): ct.click(f'[data-k={k}]');ct.wait_for_timeout(900);ct.screenshot(path=f'/tmp/c_{k}.png');o=ov(ct);ok(f'{k} ไม่ล้น '+str(o[:2]),not o)
    C('mode',text='dark');ct.click('#nav .foot button:last-child');ct.click('[data-k=find]');ct.wait_for_timeout(1500);ct.screenshot(path='/tmp/c_light.png')
    ct.set_viewport_size({'width':1100,'height':720});ct.wait_for_timeout(700);o=ov(ct);ok('จอ 1100 ไม่ล้น '+str(o[:2]),not o);ct.screenshot(path='/tmp/c_1100.png')
    ct.set_viewport_size({'width':390,'height':844});ct.click('[data-k=q]');ct.wait_for_timeout(700);o=ov(ct);ok('มือถือไม่ล้น '+str(o[:2]),not o);ct.screenshot(path='/tmp/c_phone.png')
    a.terminate();a.wait();sp.wait_for_timeout(6500);ok('ปิดโปรแกรมแล้วแถบข้างบอกชัด',sp.is_visible('#off'));
    a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);sp.wait_for_timeout(6500);ok('เปิดใหม่แล้วต่อเอง',not sp.is_visible('#off') and bool(sp.query_selector('iframe')));ct.wait_for_timeout(500);ct.reload();ct.wait_for_timeout(1500);ok('ชุดเพลงยังอยู่',ct.evaluate('fetch("/api/sets").then(r=>r.json()).then(d=>d.sets.length)')==1)
    e=[x for x in errs if 'ERR_' not in x and 'Failed to load' not in x and 'Failed to fetch' not in x];ok('ไม่มี error '+str(e[:3]),not e);ok('ไม่มี data race','DATA RACE' not in open('/tmp/kq.log').read());c.close()
finally:
  a.kill();m.kill();print('FAILED',F[0])
