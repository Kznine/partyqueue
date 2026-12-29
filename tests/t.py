import subprocess,os,shutil,time,json,sys,re
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API='http://127.0.0.1:9900/api',KQ_OEMBED='http://127.0.0.1:9900/oembed',KQ_IMG='http://127.0.0.1:9900/img',KQ_LRC='http://127.0.0.1:9900/lrc',NO_PROXY='*',KQ_GH='http://127.0.0.1:9900/gh')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1)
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
        S=lambda p,n:p.screenshot(path=f'/tmp/a_{n}.png')
        tv=ctx(1440,810);tv.goto(L+'/tv');tv.click('#begin');tv.wait_for_selector('#idle:not([hidden])');tv.wait_for_timeout(600);S(tv,'idle')
        ph=ctx(390,844,True);ph.goto(lan);ph.fill('#name','มายด์');S(ph,'join');ph.click('#join .btn.go');ph.wait_for_timeout(500)
        # ยังไม่มีคีย์: วางลิงก์ได้
        ph.fill('#find','https://youtu.be/demoSong000?si=x');ph.wait_for_selector('.card');ph.click('.card .btn.go');ph.wait_for_timeout(600)
        ok('เพิ่มด้วยลิงก์โดยไม่มีคีย์',tv.evaluate('document.querySelector("#title").textContent').startswith('คืนนี้'))
        S(tv,'wipe');tv.wait_for_timeout(3600);ok('ทีวีเล่นคลิปถูกตัว',tv.evaluate('__log.at(-1)[0]')=='demoSong000')
        # หน้าควบคุมจากมือถือ ต้องใส่รหัส
        cm=ctx(390,844,True);cm.goto(lan+'/control');cm.fill('#pin','000');cm.click('.gate .btn');cm.wait_for_timeout(300);ok('รหัสผิดเข้าไม่ได้',cm.locator('.gate').count()==1);cm.fill('#pin',pin);cm.click('.gate .btn');cm.wait_for_selector('#app:not([hidden])');cm.wait_for_timeout(500)
        ct=ctx(1440,900);ct.goto(L+'/control');ct.wait_for_timeout(500);ct.click('[data-k=set]');ct.wait_for_selector('#key');S(ct,'set')
        ct.fill('#key','BAD');ct.click('#yt form .btn');ct.wait_for_timeout(500);ok('คีย์ผิดถูกปฏิเสธ',ct.locator('#key').count()==1);ct.fill('#key','GOODKEY');ct.click('#yt form .btn');ct.wait_for_timeout(900);ok('คีย์ถูกใช้ได้',ct.locator('#key').count()==0)
        ct.click('[data-k=sets]');ct.wait_for_selector('#lib1');ct.fill('#lib1','@demo');ct.click('#lib form .btn');ct.wait_for_timeout(800);ok('ดึงคลังเพลง','4 เพลง' in ct.inner_text('#lib'))
        g=ctx(390,844,True);g.goto(lan);g.fill('#name','พี่ต้น');g.click('#join .btn.go');g.wait_for_selector('.moods');g.wait_for_timeout(1200);S(g,'home')
        def add(p,q,t):
            p.fill('#find',q);p.press('#find','Enter');p.wait_for_selector('.card');p.locator('.card',has_text=t).first.locator('.btn.go').click();p.wait_for_timeout(1300)
        g.fill('#find','โซดา');g.wait_for_timeout(700);S(g,'type');add(g,'โซดาซ่า','หมุนไปกับฉัน - ');S(g,'res');add(g,'โซดาซ่า','ไฟกระพริบ - ');add(ph,'ทะเล','ทะเล');add(ph,'อิงฟ้า','ข้อความ')
        n=json.loads(__import__('urllib.request').request.build_opener(__import__('urllib.request').request.ProxyHandler({})).open('http://127.0.0.1:9900/n').read())['search'];ok('คำซ้ำไม่เสียโควตา (%d)'%n,n==3)
        g.fill('#find','ยิ้มให้กล้อง');g.press('#find','Enter');g.wait_for_timeout(700);ok('กรองคลิปที่ฝังไม่ได้','ไม่พบเพลง' in g.inner_text('#s-find'))
        q=lambda p:p.evaluate('[...document.querySelectorAll(".queue .q b")].map(e=>e.textContent.split(" ")[0])')
        g.click('nav button:nth-of-type(2)');g.wait_for_timeout(900);S(g,'queue');ok('ลำดับเท่ากันทุกจอ',q(g)==q(tv)==q(ct)==['หมุนไปกับฉัน','ไฟกระพริบ','ทะเลข้างบ้าน','ข้อความสุดท้าย'])
        def drag(p,i,d,mid=None):
            x=p.locator('.grip').nth(i).bounding_box();h=p.locator('.q').nth(i).bounding_box()['height']+9;X,Y=x['x']+20,x['y']+22;p.mouse.move(X,Y);p.mouse.down()
            for k in range(1,16): p.mouse.move(X,Y+h*d*k/15);p.wait_for_timeout(25)
            if mid:S(p,mid)
            p.mouse.up();p.wait_for_timeout(700)
        drag(g,2,-2,'drag');print(q(g),q(tv));ok('แขกลากสลับคิว',q(g)==q(tv)==['ทะเลข้างบ้าน','หมุนไปกับฉัน','ไฟกระพริบ','ข้อความสุดท้าย'])
        drag(tv,0,3,'dragtv');print(q(g),q(tv));ok('ลากบนทีวี',q(g)==q(tv)==['หมุนไปกับฉัน','ไฟกระพริบ','ข้อความสุดท้าย','ทะเลข้างบ้าน'])
        g.locator('.grip').nth(0).press('ArrowDown');g.wait_for_timeout(500);ok('คีย์บอร์ดสลับคิว',q(tv)[0]=='ไฟกระพริบ')
        ok('แขกลบได้เฉพาะเพลงตัวเอง',g.locator('.q .ic').count()==2)
        ct.click('[data-k=ppl]');ct.click('#locks .sw >> nth=0');g.wait_for_timeout(400);ok('ล็อกคิวแล้วแขกลากไม่ได้',g.locator('.grip:visible').count()==0);ct.click('#locks .sw >> nth=0')
        r=g.evaluate('async()=>{const a=await fetch("/api/ctl",{method:"POST",headers:{"Content-Type":"application/json"},body:"{\\"do\\":\\"next\\"}"});const s=await fetch("/api/settings");return [a.status,s.status]}');ok('แขกสั่งแทนเจ้าของไม่ได้',r==[403,403])
        S(tv,'sing');ok('เนื้อร้องวิ่ง',tv.evaluate('!!document.querySelector(".roll p[aria-current]")'))
        ph.click('nav button:nth-of-type(3)');ph.wait_for_timeout(1500);S(ph,'lyr');ok('มือถือตรงบรรทัดกับทีวี',ph.inner_text('[aria-current=true].d')==tv.inner_text('[aria-current=true].d'))
        S(cm,'cm');S(ct,'ct0')
        ct.click('[data-k=ly]');ct.wait_for_timeout(500);ct.click('#offs button:nth-child(3)');ct.wait_for_timeout(400);ok('ปรับจังหวะเนื้อ','+0.5' in ct.inner_text('#offs'));S(ct,'ctly')
        cm.click('#keys button:nth-child(2)');tv.wait_for_timeout(500);ok('หยุดจากมือถือเจ้าของ',tv.evaluate('__p.s')==2);cm.click('#keys button:nth-child(2)');tv.wait_for_timeout(500);ok('เล่นต่อ',tv.evaluate('__p.s')==1)
        cm.click('#sws .tg >> nth=0');tv.wait_for_timeout(1200);x=tv.evaluate('[__p.v,__p.t]');ok('ปิดเสียงนักร้อง เล่นต่อจุดเดิม',x[0]=='demoSong008' and x[1]>8);cm.click('#sws .tg >> nth=0');tv.wait_for_timeout(600);ok('เปิดเสียงนักร้องกลับ',tv.evaluate('__p.v')=='demoSong000')
        cm.click('#sws .tg >> nth=1');tv.wait_for_timeout(700);S(tv,'nolyr');cm.click('#sws .tg >> nth=1');cm.click('#sws .tg >> nth=3');tv.wait_for_timeout(1200);S(tv,'light')
        ct.evaluate('()=>{const s=document.querySelector("#seek");s.value=100;s.dispatchEvent(new Event("input"));s.dispatchEvent(new Event("change"))}');tv.wait_for_timeout(500);ok('เลื่อนตำแหน่ง',100<=tv.evaluate('__p.t')<103)
        tv.wait_for_timeout(2600);tv.evaluate('__p.set(2)');tv.wait_for_timeout(900);ok('กดหยุดที่ตัวคลิป',cm.get_attribute('#keys button:nth-child(2)','aria-label')=='เล่น');tv.evaluate('__p.set(1)');tv.wait_for_timeout(900)
        tv.evaluate('window.__bad="demoSong002"');tv.evaluate('__p.t=221.5');tv.wait_for_timeout(5000);ok('จบเพลงแล้วต่อเอง',tv.evaluate('__p.v')=='demoSong003')
        ct.click('.q .ic >> nth=0');tv.wait_for_timeout(8200);print(tv.evaluate('[__p.v,__log]'),q(tv));ok('คลิปเล่นไม่ได้ข้ามเอง',tv.evaluate('__p.v')=='demoSong005')
        a.terminate();a.wait();time.sleep(2);print(ph.locator('#off').count(),ph.evaluate('document.querySelector("#off").hidden'));ok('แจ้งเมื่อหลุด',ph.locator('#off').is_visible());a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);tv.wait_for_timeout(3500);ok('เปิดใหม่คิวยังอยู่',q(ct)==['ทะเลข้างบ้าน'] and not ph.locator('#off').is_visible())
        tv.wait_for_timeout(300);tv.reload();tv.wait_for_timeout(1200);tv.click('#begin');tv.wait_for_timeout(1500);x=tv.evaluate('[__p.v,__p.t]');print(x);ok('เปิดทีวีใหม่เล่นเพลงเดิมต่อ',x[0]=='demoSong005' and x[1]>4)
        ok('หน้าไม่ล้นจอมือถือ',all(p.evaluate('document.documentElement.scrollWidth<=innerWidth') for p in(ph,g,cm)))
        e2=[e for e in errs if not re.search(r'40[0139]|ERR_|429',e)];ok('ไม่มี error บนหน้าเว็บ '+str(e2[:3]),not e2)
        ok('คีย์ไม่หลุดถึงแขก','GOODKEY' not in g.evaluate('async()=>JSON.stringify(await(await fetch("/api/home")).json())') and 'GOODKEY' not in open('/tmp/kq.log').read())
finally:
    a.terminate();m.terminate()
l=open('/tmp/kq.log').read();ok('ไม่มี data race','DATA RACE' not in l and 'panic' not in l);print('FAILED',F[0])
