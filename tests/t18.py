# โฟลเดอร์ส่วนขยายถูกย้ายหรือลบ: Chrome ขึ้นหน้าเทา โปรแกรมต้องรู้ตัว เปิดแอปแบบไม่พึ่งส่วนขยาย และกลับมาใช้ได้เมื่อติดตั้งใหม่
import subprocess,os,shutil,time,sys,base64,io,json
from playwright.sync_api import sync_playwright
for d in('/tmp/kqd','/tmp/prof','/tmp/prof2','/tmp/inst'): shutil.rmtree(d,ignore_errors=True)
O='/tmp/opened.txt'
if os.path.exists(O): os.remove(O)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_OPENED=O,KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*');E.pop('KQ_NO_BROWSER',None)
os.makedirs('/tmp/inst');shutil.copy('/tmp/kq','/tmp/inst/kq');lg=open('/tmp/kq.log','w');run=lambda:(subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg),time.sleep(1.5))[0]
a=run();F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/k_{n}.png')
    if os.environ.get('SHOW'): # พิมพ์รูปย่อลง log ไว้ดูหน้าตา
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=55);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
I='<img style="width:100%;height:100%;display:block;background:#468">'
PAGE='''<!doctype html><meta charset=utf-8><title>YouTube</title><style>body{margin:0}ytd-app{display:block;height:2000px}#masthead-container{position:fixed;top:0;width:100%;height:56px;background:#eee}.c{display:inline-block;width:300px;height:170px;margin:70px 8px 0}.c>a{display:block;width:300px;height:170px}</style>
<ytd-app><div id=masthead-container></div><div class=c><a id=a0 href="/watch?v=demoSong000">'''+I+'''</a></div><div class=c><a id=a1 href="/watch?v=demoSong001">'''+I+'''</a></div></ytd-app>'''
OLD='/tmp/inst/PartyQueue-Chrome';NEW='/tmp/kqd/PartyQueue-Chrome';opened=lambda:open(O).read().split() if os.path.exists(O) else []
def go(pw,prof,x):
    os.makedirs(prof+'/Default');json.dump({'extensions':{'ui':{'developer_mode':True}}},open(prof+'/Default/Preferences','w'))
    c=pw.chromium.launch_persistent_context(prof,channel='chromium',headless=True,args=['--no-proxy-server','--no-sandbox','--disable-extensions-except='+x,'--load-extension='+x],viewport={'width':1440,'height':860},locale='th-TH')
    if not c.service_workers: c.wait_for_event('serviceworker')
    c.route('https://www.youtube.com/**',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript') if 'iframe_api' in r.request.url else r.fulfill(body=PAGE,content_type='text/html'));return c
app=lambda y:any('dock=1' in f.url and '/control' in f.url for f in y.frames)
try:
  with sync_playwright() as pw:
    ok('วางส่วนขยายในโฟลเดอร์ที่ไม่หาย',os.path.exists(NEW+'/manifest.json') and os.path.exists(OLD+'/manifest.json'))
    c=go(pw,'/tmp/prof',OLD);y=c.new_page();y.goto('https://www.youtube.com/?kq=1');y.wait_for_timeout(4000);ok('ก่อนย้าย แอปขึ้นปกติ',app(y))
    shutil.rmtree(OLD);y.goto('https://www.youtube.com/?kq=1');y.wait_for_timeout(4000);print([f.url for f in y.frames]);ok('ลบโฟลเดอร์แล้วแอปไม่ขึ้น เหมือนที่เจอจริง',not app(y));shot(y,'grey')
    q=c.new_page();q.goto('http://localhost:8080/control?app=1');q.wait_for_timeout(1200);n=len(opened())
    q.evaluate('fetch("/api/open",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({page:"control"})})');y.reload();y.wait_for_timeout(26000);l=opened()[n:];ok('รู้ตัวแล้วเปิดแอปแบบใช้ได้ '+str(l),len(l)==2 and 'kq=1' in l[0] and 'ext=1' in l[1])
    q.goto(l[-1]);q.wait_for_timeout(1500);ok('แอปใช้ได้และบอกวิธีแก้ครบ',q.is_visible('#broke') and NEW in q.inner_text('#broke') and q.locator('#v-home [data-cat]').count()==10);shot(q,'fix')
    q.set_viewport_size({'width':1100,'height':660});q.wait_for_timeout(500);ok('ไม่ล้น',q.evaluate("document.querySelector('#broke').scrollWidth<=document.querySelector('#broke').clientWidth+1"))
    time.sleep(1);a.terminate();a.wait();n=len(opened());a=run();ok('เปิดโปรแกรมครั้งต่อไปไม่เจอหน้าเทาอีก '+str(opened()[n:]),len(opened())==n+1 and 'ext=1' in opened()[n]);c.close()
    c=go(pw,'/tmp/prof2',NEW);y=c.new_page();q=c.new_page();q.goto(opened()[-1]);q.wait_for_timeout(1500);n=len(opened());q.click('#broke .btn.go');y.goto('https://www.youtube.com/?kq=1');y.wait_for_timeout(26000);ok('ติดตั้งใหม่แล้วกดลอง แอปกลับมาใน YouTube '+str(opened()[n:]),app(y) and len(opened())==n+1)
    time.sleep(1);a.terminate();a.wait();n=len(opened());a=run();time.sleep(1);ok('ครั้งต่อไปเปิดแบบเดิม '+str(opened()[n:]),'kq=1' in opened()[n]);c.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
