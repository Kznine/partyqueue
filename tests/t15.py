# เซฟลิงก์ลงหน้าจอ: ไอคอน แผ่นข้อมูลแอป และลิงก์ชื่อเครื่อง
import sys,json,urllib.request
import subprocess,os,shutil,time,sys,base64,io
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*',KQ_HOSTNAME='PartyPC')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2);L='http://localhost:8080';F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/i_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((1100,900));o=io.BytesIO();im.save(o,'JPEG',quality=60);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox']);errs=[];c=b.new_context(viewport={'width':1440,'height':860},locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'))
    p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+'/control?app=1');p.wait_for_timeout(1500)
    J=lambda u:p.evaluate('u=>fetch(u).then(r=>r.json())',u);ip=J('/api/settings')['ip'];I=f'http://{ip}:8080';H='http://partypc.local:8080'
    sh=lambda x:subprocess.run(['sudo','sh','-c',x]).returncode;on=lambda:sh(f"echo '{ip} partypc.local #kq' >> /etc/hosts");off=lambda:sh("sed '/#kq/d' /etc/hosts > /tmp/hosts; cat /tmp/hosts > /etc/hosts")
    ok('มีลิงก์ชื่อเครื่อง',p.evaluate('import("/assets/app.js").then(m=>m.live.st.home)')==H)
    p.click('#nav [data-k=ppl]');p.wait_for_timeout(900);ok('หน้าปาร์ตี้มีคิวอาร์สำหรับเซฟ',p.locator('#keep .kqr svg').count()==1 and H+'/control' in p.inner_text('#keep'));p.locator('#keep').scroll_into_view_if_needed();shot(p,'party')
    for u in ['/','/control','/tv','/send']:
        x=c.new_page();x.goto(L+u);v=x.evaluate("async()=>{const o=[];for(const l of document.querySelectorAll('link[rel~=icon],link[rel=apple-touch-icon]')){const i=new Image();i.src=l.href;await i.decode();o.push([l.rel,i.naturalWidth])}return o}");ok('ไอคอนหน้า '+u,sorted(map(tuple,v))==[('apple-touch-icon',180),('icon',192),('icon',512)])
        if u in('/','/control'):
            k=c.new_cdp_session(x);mf=k.send('Page.getAppManifest');ok('Chrome อ่านข้อมูลแอปได้ '+u,not mf['errors'] and json.loads(mf['data'])['start_url']==u);e=k.send('Page.getInstallabilityErrors')['installabilityErrors'];print(e);ok('ติดตั้งเป็นแอปบนคอมได้ '+u,not [z for z in e if z['errorId']!='in-incognito'])
        x.close()
    IOS='Mozilla/5.0 (iPhone; CPU iPhone OS 18_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.6 Mobile/15E148 Safari/604.1';AND='Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36'
    def phone(ua,url):
        G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True,user_agent=ua);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(url);g.wait_for_timeout(1000)
        return g
    def keep(g):
        g.fill('#name','พี่ต้น');g.click('#join .btn.go');g.wait_for_selector('nav');g.click('nav button:has-text("คิว")');g.wait_for_timeout(300);g.click('#keep');g.wait_for_selector('.save');g.wait_for_function("!document.querySelector('.save').innerText.includes('กำลังหา')",timeout=9000)
    off();g=phone(IOS,I+'/');keep(g);t=g.inner_text('.save');ok('หาชื่อเครื่องไม่เจอ ยังบอกวิธีเซฟ','แชร์' in t and 'หน้าจอโฮม' in t and 'เลขให้คอม' in t);shot(g,'iosip')
    on();g=phone(IOS,I+'/');keep(g);ok('เจอชื่อเครื่องแล้วให้เปิดก่อนเซฟ',g.locator('.save a.go').count()==1);shot(g,'iosgo');g.click('.save a.go');g.wait_for_timeout(1800);ok('ไปลิงก์ประจำเครื่อง จำชื่อให้ และบอกวิธี',g.url==H+'/' and g.input_value('#name')=='พี่ต้น' and 'หน้าจอโฮม' in g.inner_text('.save') and 'เลขให้คอม' not in g.inner_text('.save'));shot(g,'ios')
    g.click('.save > .btn');g.click('#join .btn.go');g.wait_for_timeout(1500);ok('ใช้งานจากลิงก์ประจำเครื่องได้',g.is_visible('#app') and g.evaluate('fetch("/api/home").then(r=>r.status)')==200 and g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    g=phone(AND,H+'/?save=1');ok('Android บอกวิธีของ Chrome','จุดสามจุด' in g.inner_text('.save') and 'หน้าจอหลัก' in g.inner_text('.save'));shot(g,'android')
    g=phone(IOS+' Line/15.0',H+'/?save=1');ok('เปิดใน LINE บอกให้ไป Safari','Safari' in g.inner_text('.save'))
    g=phone(IOS,H+'/control');ok('หน้าควบคุมจากมือถือยังต้องใส่ PIN',g.evaluate('fetch("/api/settings").then(r=>r.status)')==403)
    pin=J('/api/settings')['pin'];ok('ใส่ PIN',g.evaluate('p=>fetch("/api/pin",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({pin:p})}).then(r=>r.status)',pin)==200);g.goto(H+'/control');g.wait_for_timeout(1500);g.locator('[data-k=ppl]:visible').first.click();g.wait_for_timeout(500);g.click('#keep2');g.wait_for_timeout(400);ok('หน้าควบคุมบนมือถือเซฟได้','หน้าจอโฮม' in g.inner_text('.save'));shot(g,'ctl')
    off()
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
