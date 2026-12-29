import subprocess,os,shutil,time,json,sys,re
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py']);time.sleep(.8)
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
        ct=ctx(1440,900);ct.goto(L+'/control');ct.wait_for_timeout(500);ct.fill('#find','https://youtu.be/demoSong000');ct.wait_for_selector('.card');ct.click('.card .btn.go');ct.wait_for_timeout(1500)
        ok('เตือนเมื่อทีวียังไม่เริ่ม','ยังไม่ได้เริ่ม' in ct.inner_text('#warn'));ct.screenshot(path='/tmp/w.png')
        ct.click('#warn button');ct.wait_for_timeout(300)
        tv=ctx(1440,810);tv.add_init_script("Object.defineProperty(document,'hidden',{get:()=>true})");tv.goto(L+'/tv');tv.click('#begin');tv.wait_for_timeout(1500);ok('เล่นได้แม้หน้าต่างถูกซ่อน',tv.evaluate('__p.t')>.3)
        ct.wait_for_timeout(1500);ok('คำเตือนหายเอง',ct.locator('#warn').is_hidden())
        tv.evaluate('__p.s=-1');tv.wait_for_timeout(4500);ok('ค้างแล้วสั่งเล่นซ้ำ',tv.evaluate('__p.s')==1)
        ct.click('#keys button:nth-child(2)');ct.wait_for_timeout(11000);ok('พักเพลงแล้วไม่เตือนผิด',ct.locator('#warn').is_hidden());ct.click('#keys button:nth-child(2)')
        tv.close();ct.wait_for_timeout(16500);ok('เตือนเมื่อปิดทีวี','ไม่ตอบ' in ct.inner_text('#warn'));ok('ไม่มี error '+str(errs[:3]),not errs)
finally:
    a.terminate();m.terminate()
l=open('/tmp/kq.log').read();ok('ไม่มี data race','DATA RACE' not in l and 'panic' not in l);print('FAILED',F[0])
