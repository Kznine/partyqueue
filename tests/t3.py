import subprocess,os,shutil,time,json,sys,re
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API='http://127.0.0.1:9900/api',KQ_OEMBED='http://127.0.0.1:9900/oembed',KQ_IMG='http://127.0.0.1:9900/img',KQ_LRC='http://127.0.0.1:9900/lrc',NO_PROXY='*',KQ_GH='http://127.0.0.1:9900/gh')
lg=open('/tmp/kq.log','w');shutil.rmtree('/tmp/inst',ignore_errors=True);os.makedirs('/tmp/inst');shutil.copy('/tmp/kq','/tmp/inst/kq');a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1)
F=[0]
def ok(n,c):
    print('PASS' if c else 'FAIL',n);F[0]+=not c
try:
    txt=open('/tmp/kq.log').read();lan=re.search(r'Guests\s+(\S+)',txt)[1];pin=re.search(r'PIN (\d+)',txt)[1];L='http://localhost:8080'
    with sync_playwright() as pw:
        b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox'])
        errs=[]
        def ctx(w,h,mob=False):
            c=b.new_context(viewport={'width':w,'height':h},device_scale_factor=1,has_touch=mob,locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.on('console',lambda x:x.type=='error' and errs.append(x.text));return p
        S=lambda p,n:p.screenshot(path=f'/tmp/b_{n}.png')
        ct=ctx(1440,900);ct.goto(L+'/control');ct.evaluate('fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"key",value:"GOODKEY"})})');ct.wait_for_timeout(900)
        P=lambda p,u,d:p.evaluate('async([u,d])=>{const r=await fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)});return [r.status,await r.json()]}',[u,d])
        C=lambda d,**k:P(ct,'/api/ctl',dict(do=d,**k))
        ST=lambda:ct.evaluate('import("/assets/app.js").then(m=>m.live.st)')
        tv=ctx(1440,810);tv.goto(L+'/tv');tv.click('#begin');tv.wait_for_timeout(400)
        P(ct,'/api/add',{'vid':'demoSong002'});ct.wait_for_timeout(1500);s=ST();ok('เตรียมเพลงต่อ: '+s['up']['title']+' / '+s['up']['why'],s['up'] and s['up']['vid'] not in('demoSong002','demoSong011') and not s['up'].get('kara'))
        S(ct,'ct');ok('ปุ่มเพิ่มมีข้อความและอัปเดต',ct.evaluate('[...document.querySelectorAll("#v-find .btn")].every(b=>b.textContent.trim())') and 'กำลังเล่น' in ct.inner_text('#v-find'));tv.wait_for_timeout(3000);S(tv,'tv')
        for mm in('artist',):
            C('autoBy',text=mm);ct.wait_for_timeout(700);s=ST();ok('โหมดศิลปิน '+s['up']['title'],s['up']['vid']=='demoSong003' and s['up']['why']=='ศิลปินเดียวกัน')
        C('autoSkip');ct.wait_for_timeout(500);ok('เปลี่ยนเพลงต่อ',ST()['up']['vid']!='demoSong003')
        C('autoBy',text='mood',key='kara');ct.wait_for_timeout(900);s=ST();ok('แนวคาราโอเกะ '+s['up']['title'],s['up'].get('kara') and s['up']['vid']!='demoSong011');C('autoBy',text='mix');ct.wait_for_timeout(600)
        up=ST()['up']['vid'];tv.evaluate('__p.t=199.7');tv.wait_for_timeout(4200);ok('จบแล้วเล่นต่อเอง',tv.evaluate('__p.v')==up and tv.evaluate('__p.t')>0)
        seen=['demoSong002',up]
        for k in range(8):
            C('next');ct.wait_for_timeout(420);[ct.wait_for_timeout(100) for _ in range(40) if not ST()['now']];seen.append(ST()['now']['vid'])
        print(seen);ok('ไม่ซ้ำเพลงเดิม',len(set(seen[:9]))==9);tv.wait_for_timeout(2600)
        for k in range(8): C('next');ct.wait_for_timeout(300)
        s=ST();print('ทันที',bool(s['now']),bool(s['up']));t0=time.time()
        while time.time()-t0<5 and not(ST()['now'] and ST()['up']): ct.wait_for_timeout(100)
        s=ST();print('รอ %.1f วิ'%(time.time()-t0));ok('เพลงหมดคลังก็ยังเล่นต่อ',s['now'] and s['up']);tv.wait_for_timeout(2600)
        P(ct,'/api/add',{'vid':'demoSong000'});C('next');ct.wait_for_timeout(700);s=ST();ok('คิวของคนมาก่อน',s['now']['vid']=='demoSong000' and s['now']['byId']=='host')
        tv.wait_for_timeout(5200);C('seek',value=30);tv.wait_for_timeout(1900);S(tv,'l1');tv.wait_for_timeout(260);S(tv,'l2')
        tv.evaluate("()=>{const g=__p.getCurrentTime.bind(__p);let v=0,n=0;__p.getCurrentTime=()=>{const t=performance.now();if(t-n>240){n=t;v=g()+(Math.random()-.5)*.5}return v}}")
        r=tv.evaluate("""()=>new Promise(r=>{const o=[],t0=performance.now();const R=document.querySelector('.roll'),P=[...R.children];const f=()=>{const n=performance.now();o.push([n-t0,P.findIndex(e=>e.hasAttribute('aria-current')),new DOMMatrix(getComputedStyle(R).transform).f]);n-t0<17000?requestAnimationFrame(f):r(o)};f()})""")
        ix=[a_[1] for a_ in r];vel=[(b_[2]-a_[2])/max(8,b_[0]-a_[0]) for a_,b_ in zip(r,r[1:])];ch=sum(a_!=b_ for a_,b_ in zip(ix,ix[1:]))
        print('lines',ix[0],'->',ix[-1],'changes',ch,'frames',len(r),'max px/ms',round(max(map(abs,vel)),2),'max accel',round(max(abs(b_-a_) for a_,b_ in zip(vel,vel[1:])),3))
        ok('เปลี่ยนท่อนครั้งเดียวต่อบรรทัด ไม่ย้อน แม้เวลาแกว่ง',ch==ix[-1]-ix[0]>=3 and ix==sorted(ix));ok('เลื่อนทางเดียวไม่เด้งกลับ',max(vel)<.02)
        for q in range(6): S(tv,'m%d'%q);tv.wait_for_timeout(70)
        w=tv.evaluate("()=>{const R=document.querySelector('.roll'),f=[...R.children].map(e=>[e.querySelector('span').offsetWidth<=R.clientWidth,e.querySelector('span').getClientRects().length===1&&e.offsetHeight<parseFloat(getComputedStyle(e).fontSize)*2.1]);return f.every(x=>x[0]&&x[1])}");ok('ทุกท่อนอยู่บรรทัดเดียวและไม่ล้น',w)
        bx=lambda:tv.evaluate("()=>{const a=document.querySelector('#screen').getBoundingClientRect(),d=document.querySelector('#dock').getBoundingClientRect();return [a.width/a.height,a.bottom,d.bottom,a.width]}")
        b1=bx();ok('กรอบตรงสัดส่วนคลิป %.2f'%b1[0],abs(b1[0]-1920/803)<.02);C('lyrics',on=False);tv.wait_for_timeout(1300);b2=bx();S(tv,'wide');ok('ปิดเนื้อร้องยังตรงสัดส่วนและไม่ดันปุ่มตก',abs(b2[0]-1920/803)<.02 and b2[2]<=811 and b2[3]>b1[3]);C('lyrics',on=True);tv.wait_for_timeout(1000)
        C('seek',value=25.2);tv.wait_for_timeout(1500);S(tv,'long');C('mode',text='light');tv.wait_for_timeout(1300);S(tv,'lightly');C('mode',text='dark')
        g=ctx(390,844,True);g.goto(lan);g.fill('#name','ฟ้า');g.click('#join .btn.go');g.wait_for_timeout(500);g.click('nav button:nth-of-type(3)');g.wait_for_timeout(1700);S(g,'gl');ok('บรรทัดตรงกัน',g.inner_text('[aria-current=true].d')==tv.inner_text('[aria-current=true].d'));g.click('nav button:nth-of-type(2)');g.wait_for_timeout(700);S(g,'gq')
        g.click('nav button:nth-of-type(1)');g.fill('#find','โซดาซ่า');g.press('#find','Enter');g.wait_for_selector('.card');g.wait_for_timeout(900);tt=g.locator('.card b').all_inner_texts();S(g,'one');print(tt)
        ok('ผลค้นหาไม่มีคลิปรวมและคลิปสั้น',not any('รวม' in x or 'Album' in x or 'ท่อนฮุก' in x for x in tt) and tt[0].startswith(('หมุน','ไฟ')) and not any('REACTION' in x for x in tt));ok('มีปุ่มดูคลิปรวมถ้าต้องการ','คลิปรวมเพลง 2' in g.inner_text('.chips'))
        g.locator('.chan').first.click();g.wait_for_timeout(1300);tt=g.locator('.card b').all_inner_texts();S(g,'artist');ok('ดูเพลงของศิลปิน',len(tt)==2 and all('โซดาซ่า' in x for x in tt))
        n0=ct.evaluate('fetch("/api/settings").then(r=>r.json())')['used'];g.fill('#find','รวมเพลง โซดาซ่า');g.press('#find','Enter');g.wait_for_timeout(1500);ok('ตั้งใจหาคลิปรวมก็เจอ',any('รวมเพลงฮิต' in x for x in g.locator('.card b').all_inner_texts()))
        C('auto',on=False);ct.wait_for_timeout(300);C('next');ct.wait_for_timeout(600);ok('ปิดแล้วไม่เล่นต่อเอง',ST()['now'] is None);C('autoStart');ct.wait_for_timeout(600);ok('เริ่มเองจากจอว่าง',ST()['now'] is not None);tv.wait_for_timeout(3200)
        # ปุ่มส่งจาก YouTube
        sp=ct.context.new_page();sp.goto(L+'/send?v=demoSong005');sp.wait_for_timeout(500);sp.screenshot(path='/tmp/b_send.png');n0=len(ST()['queue']);sp.click('.btn.go');ct.wait_for_timeout(600);ok('ส่งเข้าคิวจาก YouTube',len(ST()['queue'])==n0+1)
        C('autoBy',text='mix');P(ct,'/api/add',{'vid':'demoSong002','next':True});C('next');tv.wait_for_timeout(4500);ct.click('[data-k=ly]');ct.wait_for_timeout(900)
        t=tv.evaluate('__p.getCurrentTime()');ct.locator('#taps .pick').nth(2).click();ct.wait_for_timeout(600);of=ct.evaluate('fetch("/api/lyrics").then(r=>r.json())')['offset'];ok('แตะจับจังหวะ %.1f'%of,abs(of-(t-11.4))<1);tv.wait_for_timeout(500);ok('ทีวีมาอยู่ท่อนที่แตะ',tv.evaluate("[...document.querySelectorAll('.roll p')].findIndex(e=>e.hasAttribute('aria-current'))")==2);S(ct,'tap')
        ct.click('[data-k=set]');ct.wait_for_timeout(500)
        ct.locator('#upd').scroll_into_view_if_needed();ct.wait_for_timeout(300);S(ct,'set')
        # อัปเดต
        import zipfile
        def z(name,data): 
            with zipfile.ZipFile('/tmp/u.zip','w') as f:f.writestr(name,data)
        r=g.evaluate('async()=>(await fetch("/api/update",{method:"POST",headers:{"X-Party-Update":"1"},body:"x"})).status');ok('แขกอัปเดตไม่ได้',r==403)
        cm=ctx(390,844,True);cm.goto(lan+'/control');cm.fill('#pin',pin);cm.click('.gate .btn');cm.wait_for_timeout(500);r=cm.evaluate('async()=>(await fetch("/api/update",{method:"POST",headers:{"X-Party-Update":"1"},body:"x"})).status');ok('มือถือเจ้าของอัปเดตไม่ได้',r==403)
        z('PartyQueue/PartyQueue.exe',b'#!/bin/sh\nexit 1\n');ct.set_input_files('#zip','/tmp/u.zip');ct.wait_for_timeout(900);ok('ไฟล์เสียไม่ทับของเดิม','รุ่นเดิม' in ct.inner_text('#toasts') and os.path.getsize('/tmp/inst/kq')>1e6)
        q0=[x['vid'] for x in ST()['queue']];now0=ST()['now']['vid'];z('PartyQueue/PartyQueue.exe',open('/tmp/kq2','rb').read());ct.wait_for_timeout(700);ct.set_input_files('#zip','/tmp/u.zip');ct.wait_for_timeout(9000)
        s=ST();ok('อัปเดตเป็นรุ่นใหม่ '+s['ver'],s['ver']=='9.9');ok('คิวและเพลงยังอยู่',[x['vid'] for x in s['queue']]==q0 and s['now']['vid']==now0);ok('ทีวีเล่นต่อเอง',tv.evaluate('window.__p&&__p.v')==now0 and tv.evaluate('__p.s')==1);ok('มือถือกลับมาเอง',g.locator('nav').is_visible())
        x=subprocess.run(['/tmp/inst/kq'],env=E,input='\n',capture_output=True,text=True,timeout=10).stdout;ok('กันเปิดซ้อน','เปิดอยู่แล้ว' in x)
        # YouTube ล่ม
        C('clear');tv.evaluate('()=>{const l=__p.load;__p.load=function(a,b){this.v=a.videoId;setTimeout(()=>this.o.events.onError({data:150}),30)}}');C('next');tv.wait_for_timeout(24000);s=ST();ok('ล่มแล้วหยุดไล่ข้าม',s['autoOff'] and s['now'] is None)
        e2=[e for e in errs if not re.search(r'40[0139]|ERR_|429',e)];ok('ไม่มี error '+str(e2[:3]),not e2)
finally:
    a.terminate();m.terminate();subprocess.run(['pkill','-9','-x','kq'])
l=open('/tmp/kq.log').read();ok('ไม่มี data race','DATA RACE' not in l and 'panic' not in l);print('FAILED',F[0])
