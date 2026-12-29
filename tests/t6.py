# แสงตามเสียง: ใช้ไมค์จำลองของ Chromium ที่ส่งเสียงบี๊บ
import subprocess,os,shutil,time,sys
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1)
F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n);F[0]+=not c
try:
    with sync_playwright() as pw:
        b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--use-fake-device-for-media-stream','--use-fake-ui-for-media-stream'])
        c=b.new_context(viewport={'width':1440,'height':810},locale='th-TH',permissions=['microphone']);c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'))
        errs=[];tv=c.new_page();tv.on('pageerror',lambda e:errs.append(str(e)));tv.goto('http://localhost:8080/tv');tv.click('#begin');tv.wait_for_timeout(500)
        tv.evaluate('fetch("/api/add",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({vid:"demoSong000"})})');tv.wait_for_timeout(3500)
        tv.mouse.move(300,300);tv.click('#dock [aria-label="ตั้งค่าแสงตามเสียง"]');tv.wait_for_selector('#opts[open]');ok('ยังไม่เลือกช่อง ไม่ขึ้นข้อความ',tv.inner_text('#lvt')=='')
        n=tv.locator('#mic option').count();ok(f'มีช่องเสียงให้เลือก {n}',n>1);tv.select_option('#mic',index=1)
        try: tv.wait_for_function("document.querySelector('#lvt').textContent==='ได้ยินเสียงแล้ว'",timeout=6000);r=True
        except Exception: r=False
        ok('บอกว่าได้ยินเสียง: '+tv.inner_text('#lvt'),r);tv.screenshot(path='/tmp/d_mic.png')
        v=tv.evaluate("""()=>new Promise(r=>{const o=[],t=performance.now();(function f(){o.push(+document.querySelector('#glow').style.opacity);performance.now()-t<4000?requestAnimationFrame(f):r([Math.min(...o),Math.max(...o)])})()})""");ok(f'แสงขยับตามเสียง {v}',v[1]-v[0]>.05)
        tv.select_option('#mic','');tv.wait_for_timeout(300);ok('ปิดแล้วเงียบ',tv.inner_text('#lvt')=='');ok('ไม่มี error '+str(errs[:3]),not errs)
finally: a.terminate();m.terminate()
print('FAILED',F[0])
