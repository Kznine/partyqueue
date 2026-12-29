# ทดสอบบน Windows จริง: อัปเดตจากรุ่น 1.5 ต่อเนื่องหลายรุ่น, คิวไม่หาย, ส่วนขยายในโฟลเดอร์ภาษาไทยมีช่องว่าง, ตัวช่วย cloudflared
import subprocess,os,shutil,time,json,sys,hashlib,threading,zipfile,re,urllib.request
from http.server import ThreadingHTTPServer,BaseHTTPRequestHandler
R=os.path.dirname(os.path.dirname(os.path.abspath(__file__)));W=os.path.join(R,'win-out');shutil.rmtree(W,ignore_errors=True);os.makedirs(W)
BASE='e10a26a' # รุ่น 1.5
F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def build(src,ver,out):
    p=os.path.join(src,'update.go');t=open(p,encoding='utf-8').read()
    open(p,'w',encoding='utf-8',newline='\n').write(re.sub(r'version = "[^"]+"',f'version = "{ver}"',t))
    subprocess.run(['go','build','-o',out,'.'],cwd=src,check=True);open(p,'w',encoding='utf-8',newline='\n').write(t)
old=os.path.join(W,'src15');subprocess.run(['git','worktree','add','--force',old,BASE],cwd=R,check=True)
build(old,'1.5',W+'/v15.exe')
for v in('9.7','9.8','9.9'):
    build(R,v,W+f'/{v}.exe')
    with zipfile.ZipFile(W+f'/{v}.zip','w',zipfile.ZIP_DEFLATED) as z: z.write(W+f'/{v}.exe','PartyQueue/PartyQueue.exe')
GH={'v':''}
class H(BaseHTTPRequestHandler):
    def log_message(self,*a): pass
    def do_GET(self):
        def out(b,c=200): self.send_response(c);self.send_header('Content-Length',str(len(b)));self.end_headers();self.wfile.write(b)
        if self.path.startswith('/z/'): return out(open(W+'/'+self.path[3:],'rb').read())
        if self.path.startswith('/repos/') and GH['v']:
            b=open(W+f"/{GH['v']}.zip",'rb').read();return out(json.dumps({'tag_name':'v'+GH['v'],'assets':[{'name':'PartyQueue.zip','digest':'sha256:'+hashlib.sha256(b).hexdigest(),'browser_download_url':f"http://127.0.0.1:9900/z/{GH['v']}.zip"}]}).encode())
        out(b'{}',404)
threading.Thread(target=ThreadingHTTPServer(('127.0.0.1',9900),H).serve_forever,daemon=True).start()
D=os.path.join(W,'ปาร์ตี้ ปีใหม่');os.makedirs(D);EXE=os.path.join(D,'PartyQueue.exe');shutil.copy(W+'/v15.exe',EXE)
E=dict(os.environ,KQ_DATA=W+'\\data',KQ_NO_BROWSER='1',KQ_GH='http://127.0.0.1:9900');E.pop('KQ_PORT',None)
def call(p,d=None):
    r=urllib.request.Request('http://localhost:8080'+p,data=None if d is None else json.dumps(d).encode(),headers={'Content-Type':'application/json','Sec-Fetch-Site':'same-origin'})
    try:
        with urllib.request.urlopen(r,timeout=90) as x: return json.loads(x.read())
    except urllib.error.HTTPError as e: return json.loads(e.read())
def ver(want,t=40):
    v=''
    for _ in range(t*2):
        try: v=call('/api/settings')['ver']
        except Exception: v=''
        if v==want: return v
        time.sleep(.5)
    return v
def start(): subprocess.Popen([EXE],env=E,cwd=D,creationflags=subprocess.CREATE_NEW_CONSOLE)
try:
    start();ok('เปิดรุ่น 1.5 ได้',ver('1.5')=='1.5')
    print(call('/api/ctl',{'do':'volume','value':37}));time.sleep(1.5)
    for v in('9.7','9.8','9.9'): # ครั้งที่สองขึ้นไปในรอบเดียวกัน โปรแกรมถูกเปิดมาจากการอัปเดต
        GH['v']=v;c=call('/api/settings/set',{'do':'checkUpdate'});r=call('/api/settings/set',{'do':'update'});g=ver(v);ok(f'อัปเดตเป็น {v} (ได้ {g}) {json.dumps(r,ensure_ascii=False)}',g==v)
    s=json.load(open(W+'/data/state.json',encoding='utf-8'));ok('การตั้งค่ายังอยู่',s['State']['volume']==37)
    time.sleep(3);l=os.listdir(D);ok('ไม่เหลือไฟล์ค้าง '+str(l),sorted(l)==['PartyQueue-Chrome','PartyQueue.exe'])
    n=subprocess.run(['tasklist','/FI','IMAGENAME eq PartyQueue.exe','/FO','CSV','/NH'],capture_output=True,text=True).stdout.count('PartyQueue.exe');ok(f'เหลือโปรแกรมตัวเดียว ({n})',n==1)
    subprocess.run(['taskkill','/F','/IM','PartyQueue.exe'],capture_output=True);time.sleep(1);shutil.copy(W+'/v15.exe',EXE);start();ok('เปิดรุ่นเก่าแล้วอัปเดตเองตอนเปิด',ver('9.9')=='9.9')
    # ไฟร์วอลล์: โฟลเดอร์มีช่องว่างและภาษาไทย อนุญาตเฉพาะโปรแกรมนี้ในวงเดียวกัน
    q=subprocess.run([EXE,'--allow-wifi','8080']).returncode;z=subprocess.run(['powershell','-NoProfile','-Command',"[Console]::OutputEncoding=[Text.Encoding]::UTF8;Get-NetFirewallRule -DisplayName PartyQueue|%{$a=$_|Get-NetFirewallAddressFilter;$p=$_|Get-NetFirewallPortFilter;$x=$_|Get-NetFirewallApplicationFilter;\"$($_.Action) $($a.RemoteAddress) $($p.LocalPort) $($x.Program)\"}"],capture_output=True,text=True,encoding='utf-8').stdout.strip();ok('อนุญาตในไฟร์วอลล์ '+z,q==0 and z=='Allow LocalSubnet 8080 '+EXE)
    subprocess.run(['powershell','-NoProfile','-Command','Remove-NetFirewallRule -DisplayName PartyQueue'])
    # หน้าต่างเดียว: รายงานตัวเป็นส่วนขยายรุ่นใหม่ แล้วสั่งเปิด ต้องได้ Chrome แบบแอปที่หน้า YouTube
    r=urllib.request.Request('http://localhost:8080/api/ext/hello',data=b'{"ver":"1.2"}',headers={'Content-Type':'application/json','Origin':'chrome-extension://eienkfalepagnhogjdgobeaghchmagdf'});ok('รับรายงานจากส่วนขยาย',bool(json.loads(urllib.request.urlopen(r).read())['ver']))
    call('/api/open',{'page':'control'});time.sleep(3)
    p=subprocess.run(['powershell','-NoProfile','-Command',"(Get-CimInstance Win32_Process -Filter \"Name='chrome.exe'\").CommandLine"],capture_output=True,text=True,encoding='utf-8',errors='ignore').stdout;ok('เปิดหน้าต่างเดียวด้วย Chrome',any('--app=https://www.youtube.com/?kq=1' in x for x in p.splitlines()));subprocess.run(['taskkill','/F','/IM','chrome.exe'],capture_output=True)
    # แถบข้าง
    from playwright.sync_api import sync_playwright
    X=os.path.join(D,'PartyQueue-Chrome')
    with sync_playwright() as pw:
        c=pw.chromium.launch_persistent_context(W+'/prof',channel='chromium',headless=True,args=['--disable-extensions-except='+X,'--load-extension='+X],viewport={'width':400,'height':900})
        w=c.service_workers[0] if c.service_workers else c.wait_for_event('serviceworker');ok('ส่วนขยายโหลดจากโฟลเดอร์ภาษาไทย','eienkfalepagnhogjdgobeaghchmagdf' in w.url)
        p=c.new_page();p.goto('chrome-extension://eienkfalepagnhogjdgobeaghchmagdf/panel.html');f=None
        for _ in range(50):
            f=next((f for f in p.frames if '/control' in f.url),None)
            if f and f.query_selector('#app:not([hidden])'): break
            p.wait_for_timeout(200)
        ok('แถบข้างต่อโปรแกรมได้',bool(f and f.query_selector('#app:not([hidden])')));p.screenshot(path=W+'/panel.png')
        t=c.new_page();t.set_viewport_size({'width':1280,'height':720});t.goto('http://localhost:8080/tv');t.wait_for_timeout(1500);ok('หน้าทีวีขึ้น',t.is_visible('#begin'));t.screenshot(path=W+'/tv.png');c.close()
finally:
    subprocess.run(['taskkill','/F','/IM','PartyQueue.exe'],capture_output=True);subprocess.run(['git','worktree','remove','--force',old],cwd=R)
# ดาวน์โหลดตัวช่วยของจริงและตรวจลายนิ้วมือ ไม่เปิดลิงก์
r=subprocess.run(['go','test','-count=1','-run','TestTunnelDownload','-v','.'],cwd=R,env=dict(os.environ,KQ_NET_TEST='1'),capture_output=True,text=True,encoding='utf-8');print(r.stdout[-1500:],r.stderr[-500:]);ok('ดาวน์โหลด cloudflared จริงและเปิดได้','--- PASS: TestTunnelDownload' in r.stdout)
print('FAILED',F[0]);sys.exit(F[0]>0)
