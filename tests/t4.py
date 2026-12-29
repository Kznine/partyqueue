import subprocess,os,shutil,time,json,sys,re
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);ed=subprocess.Popen([sys.executable,'/home/claude/test/edge.py']);time.sleep(.8)
E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API='http://127.0.0.1:9900/api',KQ_OEMBED='http://127.0.0.1:9900/oembed',KQ_IMG='http://127.0.0.1:9900/img',KQ_LRC='http://127.0.0.1:9900/lrc',NO_PROXY='*',KQ_GH='http://127.0.0.1:9900/gh',KQ_TUNNEL='/home/claude/test/faketunnel.sh')
lg=open('/tmp/kq.log','w');shutil.rmtree('/tmp/inst',ignore_errors=True);os.makedirs('/tmp/inst');shutil.copy('/tmp/kq','/tmp/inst/kq');a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1)
F=[0]
def ok(n,c):
    print('PASS' if c else 'FAIL',n);F[0]+=not c
try:
    txt=open('/tmp/kq.log').read();lan=re.search(r'Guests\s+(\S+)',txt)[1];pin=re.search(r'PIN (\d+)',txt)[1];L='http://localhost:8080'
    with sync_playwright() as pw:
        b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox','--host-resolver-rules=MAP fake-party-one-two.trycloudflare.com 127.0.0.1'])
        errs=[]
        def ctx(w,h,mob=False):
            c=b.new_context(viewport={'width':w,'height':h},device_scale_factor=1,has_touch=mob,locale='th-TH');c.route('https://www.youtube.com/iframe_api',lambda r:r.fulfill(path='/home/claude/test/yt_fake.js',content_type='text/javascript'));p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.on('console',lambda x:x.type=='error' and errs.append(x.text));return p
        S=lambda p,n:p.screenshot(path=f'/tmp/b_{n}.png')
        ct=ctx(1440,900);ct.goto(L+'/control');ct.evaluate('fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"key",value:"GOODKEY"})})');ct.wait_for_timeout(900)
        P=lambda p,u,d:p.evaluate('async([u,d])=>{const r=await fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)});return [r.status,await r.json()]}',[u,d])
        C=lambda d,**k:P(ct,'/api/ctl',dict(do=d,**k))
        ST=lambda:ct.evaluate('import("/assets/app.js").then(m=>m.live.st)')
        import zipfile,urllib.request
        op=urllib.request.build_opener(urllib.request.ProxyHandler({}));G=lambda u:op.open(u).read()
        W='http://fake-party-one-two.trycloudflare.com:9911'
        S1=lambda d,**k:P(ct,'/api/settings/set',dict(do=d,**k))
        ok('ปิดไว้ก่อนจนกว่าจะเปิดเอง',ST()['pub']=='' and ST()['url'].startswith('http://1'))
        tv=ctx(1440,810);tv.goto(L+'/tv');tv.wait_for_timeout(500);S(tv,'start');tv.click('#net .sw');tv.wait_for_timeout(700);ok('เปิดลิงก์จากหน้าเริ่ม',ST()['pub']=='on' and ST()['url']=='https://fake-party-one-two.trycloudflare.com');tv.click('#begin');tv.wait_for_timeout(900);S(tv,'net')
        g=ctx(390,844,True);g.goto(W);g.fill('#name','เพื่อนไกล');g.click('#join .btn.go');g.wait_for_selector('.moods');g.fill('#find','โซดาซ่า');g.press('#find','Enter');g.wait_for_selector('.card');g.locator('.card .btn.go').first.click();g.wait_for_timeout(700)
        ok('แขกนอกบ้านเพิ่มเพลงได้',ST()['now']['by']=='เพื่อนไกล');t0=time.time();P(ct,'/api/add',{'vid':'demoSong001'})
        while 'คิว 1' not in g.inner_text('nav') and time.time()-t0<5: g.wait_for_timeout(30)
        d=time.time()-t0;ok('คิวอัปเดตถึงแขกนอกบ้าน %.2f วิ'%d,d<1);tv.wait_for_timeout(5000);g.click('nav button:nth-of-type(3)');g.wait_for_timeout(3000);ok('เนื้อร้องตรงกับทีวี',g.inner_text('[aria-current=true].d')==tv.inner_text('[aria-current=true].d'))
        r=g.evaluate("""async()=>{const f=(u,o)=>fetch(u,o).then(r=>r.status);const J={'Content-Type':'application/json'};return [await f('/api/settings'),await f('/api/ctl',{method:'POST',headers:J,body:'{"do":"next"}'}),await f('/api/settings/set',{method:'POST',headers:J,body:'{"do":"public","on":false}'})]}""");ok('แขกนอกบ้านไม่มีสิทธิ์เจ้าของ',r==[403,403,403])
        x=ctx(390,844,True);x.goto(W+'/control');x.wait_for_timeout(500);ok('หน้าควบคุมนอกบ้านต้องใส่รหัส',x.locator('.gate').count()==1);x.fill('#pin',pin);x.click('.gate .btn');x.wait_for_selector('#app:not([hidden])');x.wait_for_timeout(600);x.click('#keys button:nth-child(2)');tv.wait_for_timeout(700);ok('คุมจากนอกบ้านได้',tv.evaluate('__p.s')==2);x.click('#keys button:nth-child(2)')
        r=x.evaluate('async()=>[(await fetch("/api/update",{method:"POST",headers:{"X-Party-Update":"1"},body:"x"})).status,(await fetch("/api/open",{method:"POST",headers:{"Content-Type":"application/json"},body:"{\\"page\\":\\"tv\\"}"})).status]');ok('ส่งไฟล์โปรแกรมจากนอกบ้านไม่ได้',r==[403,403])
        ct.click('[data-k=set]');ct.wait_for_timeout(600);S(ct,'pub')
        S1('public',on=False);ct.wait_for_timeout(600);ok('ปิดแล้วกลับไปใช้ Wi-Fi',ST()['pub']=='' and ST()['url'].startswith('http://1') and subprocess.run(['pgrep','-f','sleep 600']).returncode!=0)
        S1('public',on=True);ct.wait_for_timeout(600);subprocess.run(['pkill','-f','sleep 600']);ct.wait_for_timeout(400);e=ST()['pub'];ct.wait_for_timeout(5600);ok('ลิงก์หลุดแล้วต่อใหม่เอง',e=='error' and ST()['pub']=='on')
        # อัปเดต
        with zipfile.ZipFile('/tmp/rel.zip','w') as f:f.writestr('PartyQueue/PartyQueue.exe',open('/tmp/kq2','rb').read())
        ok('ยังไม่มีรุ่นใหม่',S1('checkUpdate')[1]['version']=='');G('http://127.0.0.1:9900/ghset?v=9.9&bad='+'0'*64);ok('เจอรุ่นใหม่',S1('checkUpdate')[1]['version']=='9.9');ct.wait_for_timeout(300);S(ct,'newv')
        r=S1('update');ok('ไฟล์ถูกแก้ไขไม่ยอมติดตั้ง',r[0]==502 and 'ไม่ตรงกับต้นฉบับ' in r[1]['error'] and ST()['ver']!='9.9');G('http://127.0.0.1:9900/ghset?v=9.9')
        x.wait_for_timeout(300);x.click('#newv .btn');ct.wait_for_timeout(9500);s=ST();ok('อัปเดตจากมือถือปุ่มเดียว',s['ver']=='9.9' and s['newVer']=='');ok('ลิงก์กลับมาเอง',s['pub']=='on')
        a.poll();subprocess.run(['pkill','-9','-x','kq']);time.sleep(.6);shutil.copy('/tmp/kq','/tmp/inst/kq');a=subprocess.Popen(['/tmp/inst/kq'],env=E,stdout=lg,stderr=lg);ct.wait_for_timeout(7000);ok('เปิดโปรแกรมแล้วอัปเดตเอง',ST()['ver']=='9.9')
        e2=[e for e in errs if not re.search(r'40[0139]|ERR_|429|50[0-9]|530',e)];ok('ไม่มี error '+str(e2[:3]),not e2)
finally:
    a.terminate();m.terminate();ed.terminate();subprocess.run(['pkill','-f','sleep 600']);subprocess.run(['pkill','-9','-x','kq'])
l=open('/tmp/kq.log').read();ok('ไม่มี data race','DATA RACE' not in l and 'panic' not in l);print('FAILED',F[0])
