# คอมเปิด VPN อยู่ คิวอาร์ต้องเป็นที่อยู่ที่มือถือในบ้านเข้าได้
import subprocess,os,shutil,time,sys,base64,io
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
# จำลองคอมที่เปิด VPN แบบ Keng: การ์ดอุโมงค์ 10.2.0.2/32 เป็นทางออกเน็ต
def sh(x): return subprocess.run('sudo '+x,shell=True).returncode
sh('ip tuntap add dev kqvpn mode tun');sh('ip addr add 10.2.0.2/32 dev kqvpn');sh('ip link set kqvpn up');sh('ip route add 8.8.8.8/32 dev kqvpn')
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
    p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(L+'/control?app=1');p.wait_for_timeout(1200)
    J=lambda u:p.evaluate('u=>fetch(u).then(r=>r.json())',u);ST=lambda:p.evaluate('import("/assets/app.js").then(m=>m.live.st)')
    s=J('/api/settings');print(s['nets'],s['ip']);k={x['ip']:x['kind'] for x in s['nets']}
    ok('การ์ดอุโมงค์ถูกมองเป็น VPN',k.get('10.2.0.2')=='vpn');ok('คิวอาร์ใช้ที่อยู่จริง',k[s['ip']]=='lan' and ST()['url']==f"http://{s['ip']}:8080" and ST()['vpn']=='on')
    ok('ที่อยู่ในคิวอาร์เปิดได้จริง',subprocess.run(['curl','-s','--noproxy',s['ip'],'-o','/dev/null','-w','%{http_code}',f"http://{s['ip']}:8080/"],capture_output=True,text=True).stdout=='200')
    p.click('#nav [data-k=ppl]');p.wait_for_timeout(900);ok('บอกเรื่อง VPN และให้เลือกเครือข่าย','เปิด VPN อยู่' in p.inner_text('#pub') and p.locator('#nets .pick').count()==len(s['nets']) and p.locator('#nets [aria-pressed=true]').inner_text().find(s['ip'])>=0);shot(p,'nets')
    t=c.new_page();t.on('pageerror',lambda e:errs.append(str(e)));t.goto(L+'/tv');t.click('#begin');t.wait_for_timeout(1200);ok('ทีวีบอกตามปกติ','Wi-Fi' in t.inner_text('body'))
    p.click('#nets .pick:has-text("10.2.0.2")');p.wait_for_timeout(1200);st=ST();ok('เลือกเองได้และเตือน',st['url']=='http://10.2.0.2:8080' and st['vpn']=='only' and 'สแกนไม่ได้' in p.inner_text('#pub'));ok('ทีวีบอกให้ปิด VPN','ปิด VPN' in t.inner_text('body'));shot(t,'tvvpn')
    sh('ip link del kqvpn');[p.wait_for_timeout(500) for _ in range(40) if ST().get('vpn')];p.wait_for_timeout(700);st=ST();ok('ปิด VPN แล้วคิวอาร์เปลี่ยนเอง',st['url']==f"http://{s['ip']}:8080" and not st.get('vpn') and 'VPN' not in p.inner_text('#pub') and 'ปิด VPN' not in t.inner_text('body'))
    sh('ip tuntap add dev kqvpn mode tun');sh('ip addr add 10.2.0.2/32 dev kqvpn');sh('ip link set kqvpn up');sh('ip route add 8.8.8.8/32 dev kqvpn')
    p.evaluate('ip=>fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"ip",value:ip})})',s['ip']);[p.wait_for_timeout(500) for _ in range(40) if not ST().get('vpn')];ok('เปิด VPN กลางงานไม่แย่งคิวอาร์',ST()['url']==f"http://{s['ip']}:8080" and ST()['vpn']=='on')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill();sh('ip link del kqvpn')
print('FAILED',F[0])
