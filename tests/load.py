# วัดงานที่จอทีวีใช้ระหว่างเล่นเพลง (ไม่ใช่ชุดผ่านหรือตก): python3 tests/load.py ป้าย [ตั้งค่า]
import subprocess,os,shutil,time,sys
from playwright.sync_api import sync_playwright
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';L='http://localhost:8080';shutil.rmtree('/tmp/kqd',ignore_errors=True)
app=subprocess.Popen([os.environ.get('KQ','/tmp/kq')],env=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*'),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(1.3)
def cpu():
    t=0
    for p in os.listdir('/proc'):
        if p.isdigit():
            try:
                s=open(f'/proc/{p}/stat').read();
                if 'chrom' in s or 'headless' in s: f=s.rsplit(')',1)[1].split();t+=int(f[11])+int(f[12])
            except OSError: pass
    return t/os.sysconf('SC_CLK_TCK')
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--autoplay-policy=no-user-gesture-required'])
    def page(url):
        c=b.new_context(viewport={'width':1920,'height':1080},locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.goto(L+url);p.wait_for_timeout(700);return p
    tv=page('/tv');tv.click('#begin');tv.wait_for_timeout(900);P=lambda u,d:tv.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d]);P('/api/add',{'vid':'demoSong000'});P('/api/ctl',{'do':'fest','on':True})
    if sys.argv[1]=='queue':
        for i in range(170): P('/api/add',{'vid':'manySong%03d'%i})
    if len(sys.argv)>2: P('/api/ctl',{'do':sys.argv[2],'on':True})
    tv.wait_for_timeout(5000);FPS="new Promise(r=>{let n=0,t=performance.now();const f=()=>{n++;performance.now()-t>8000?r(n/8):requestAnimationFrame(f)};f()})"
    c0=cpu();f=tv.evaluate(FPS);print('LOAD',sys.argv[1],'ทีวีอย่างเดียว','fps',round(f,1),'cpu',round((cpu()-c0)/8,2),flush=True)
    c=page('/control?app=1');c.wait_for_timeout(5000);c0=cpu();f=tv.evaluate(FPS);print('LOAD',sys.argv[1],'กับหน้าควบคุม','fps',round(f,1),'cpu',round((cpu()-c0)/8,2),flush=True);b.close()
finally: app.kill();m.kill()
