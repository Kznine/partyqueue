# เพลย์ลิสต์พร้อมใช้แยกหมวด และช่องค้นในคลัง ใส่ real เพื่อตรวจว่าคลิปทุกตัวยังอยู่บน YouTube จริง
import sys,json,urllib.request,urllib.parse
from concurrent.futures import ThreadPoolExecutor
if 'real' in sys.argv:
    def chk(s):
        try: d=json.load(urllib.request.urlopen('https://www.youtube.com/oembed?format=json&url='+urllib.parse.quote('https://www.youtube.com/watch?v='+s['vid']),timeout=20));return None if d['title'] else s
        except Exception as e: return s,str(e)
    l=[s for r in json.load(open('/home/claude/app/ready.json',encoding='utf8')) for s in r['songs']];bad=[x for x in ThreadPoolExecutor(6).map(chk,l) if x];print('REAL',len(l),'เพลง ใช้ไม่ได้',bad);sys.exit(bool(bad))
import subprocess,os,shutil,time,sys,base64,io
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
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
    P=lambda u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    n=J('/api/ready')['cats'];ok('มีครบ 10 หมวด เพลงปีใหม่มาก่อน',len(n)==10 and n[0]['name']=='เพลงปีใหม่' and sum(len(x['songs']) for x in n)==161);ok('หน้าแรกมีหมวดให้กด',p.locator('#v-home [data-cat]').count()==10);shot(p,'home')
    p.click('#v-home [data-cat=r-kpop]');p.wait_for_timeout(700);ok('หมวด K-pop มีเพลง JENNIE','Power Trip' in p.inner_text('#v-list') and 'SOLO' in p.inner_text('#v-list'));shot(p,'jennie');p.click('#nav [data-k=home]');p.wait_for_timeout(500)
    P('/api/ctl',{'do':'x'});p.evaluate('fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"key",value:"GOODKEY"})})');p.wait_for_timeout(900);n=J('/api/ready')['cats'];k=[x for x in n if x['id']=='r-kara'][0]
    ok('ใส่ key แล้วรู้ความยาว และคลิปที่ถูกลบหายไป',all(s['dur']>0 for x in n for s in x['songs']) and 'VHRxqJlu6Cc' not in [s['vid'] for s in k['songs']] and sum(len(x['songs']) for x in n)==160)
    q0=J('/api/settings');p.reload();p.wait_for_timeout(1500)
    p.click('#nav [data-k=home]');p.click('#v-home [data-cat=r-nye]');p.wait_for_timeout(700);ok('เปิดหมวดปีใหม่',p.inner_text('#lhead h1')=='เพลงปีใหม่' and p.locator('#v-list .hit').count()==14 and not p.locator('#v-list button:text-is("ลบ")').count());shot(p,'cat')
    p.fill('#lfind','abba');p.wait_for_timeout(200);ok('กรองในหมวด',p.locator('#v-list .hit').count()==1);p.fill('#lfind','');p.wait_for_timeout(200)
    p.click('#v-list button:text-is("เล่นทั้งหมด")');p.wait_for_timeout(1500);st=ST();ok('เล่นทั้งหมวด',st['now']['vid']==n[0]['songs'][0]['vid'] and len(st['queue'])==13)
    p.click('#v-list button:text-is("เก็บเป็นของฉัน")');p.wait_for_timeout(700);z=J('/api/sets')['sets'];ok('เก็บเป็นของฉันได้',z[0]['name']=='เพลงปีใหม่' and len(z[0]['songs'])==14)
    ok('หมวดในโปรแกรมลบทั้งหมวดไม่ได้','error' in P('/api/sets/do',{'do':'delete','id':'r-nye'}) and len(J('/api/ready')['cats'])==10)
    # เตรียมเนื้อร้องล่วงหน้า (คลังเนื้อจำลองไม่มีเพลงพวกนี้ จึงใส่เองหนึ่งเพลง)
    W=lambda s,t=20:[p.wait_for_timeout(400) for _ in range(int(t/.4)) if not p.evaluate(s)]
    P('/api/sets/do',{'do':'add','id':z[0]['id'],'vid':'demoSong000'});p.click('#nav [data-k=sets]');p.wait_for_timeout(500);p.click('#sets .tile button');p.wait_for_timeout(900);ok('ก่อนหาเนื้อบอกให้เตรียม','เตรียมเนื้อร้อง'==p.inner_text('#v-list .prep button'))
    p.click('#v-list .prep button');W("document.querySelector('#v-list .prep p').textContent.startsWith('เนื้อร้องพร้อม') && document.querySelector('#v-list .prep button').textContent=='หาอีกครั้ง'");ok('เตรียมเนื้อทั้งเพลย์ลิสต์ '+p.inner_text('#v-list .prep p'),'พร้อม 1 จาก 15' in p.inner_text('#v-list .prep p') and 'เอง 14' in p.inner_text('#v-list .prep p') and p.locator('#v-list .lyr.miss:visible').count()==14);shot(p,'prep')
    P('/api/lyrics/set',{'vid':n[0]['songs'][3]['vid'],'text':'[00:01.00]ก\n[00:05.00]ข\n[00:09.00]ค'});p.click('#nav [data-k=home]');p.click('#v-home [data-cat=r-nye]');p.wait_for_timeout(900);ok('ใส่เองแล้วนับว่าพร้อม','พร้อม 1 จาก 14' in p.inner_text('#v-list .prep p'))
    p.click('#v-list .hit:nth-child(3) .lyr');p.wait_for_timeout(1500);ok('กดป้ายแล้วไปหน้าใส่เนื้อของเพลงนั้น',p.is_visible('#own') and ST()['now']['vid']==n[0]['songs'][2]['vid'])
    p.click('#nav [data-k=home]');p.click('#v-home [data-cat=r-kara]');p.wait_for_timeout(700);ok('หมวดคาราโอเกะไม่ต้องหาเนื้อ',not p.is_visible('#v-list .prep'))
    p.click('#nav [data-k=sets]');p.wait_for_timeout(700);shot(p,'library');ok('คลังเพลงมีหมวดและเพลย์ลิสต์ของคุณ',p.locator('#v-sets [data-cat]').count()==10 and p.locator('#sets .tile').count()==1)
    p.fill('#sfind','เบิร์ด');p.wait_for_timeout(700);v=p.locator('#found .hit').count();ok('ค้นชื่อศิลปินเจอข้ามหมวด',v>10 and not p.is_visible('#rcat') and not p.is_visible('#sets'));shot(p,'search')
    p.fill('#sfind','คาราโอเกะ loso');p.wait_for_timeout(700);ok('ค้นหมวดพร้อมศิลปิน',p.locator('#found .hit').count()==2)
    a0=len(ST()['queue']);p.click('#found .hit [aria-label^="เพิ่มเข้าคิว"]');p.wait_for_timeout(700);ok('เพิ่มจากผลค้นหา',len(ST()['queue'])==a0+1);p.fill('#sfind','');p.wait_for_timeout(200);ok('ล้างคำค้นแล้วกลับมาเหมือนเดิม',p.is_visible('#rcat') and p.is_visible('#sets'))
    # มือถือแขก
    G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(L+'/');g.wait_for_timeout(900)
    if g.is_visible('#name'): g.fill('#name','พี่ต้น');g.click('#join .btn.go')
    g.wait_for_selector('.moods');g.wait_for_timeout(700);g.screenshot(path='/tmp/g0.png');shot(g,'phone');g.click('[data-cat=r-inter]');g.wait_for_timeout(500);ok('แขกเปิดหมวดได้',g.locator('.hits .hit').count()==19 and 'ใส่คิวทั้งหมวด' not in g.inner_text('body'));shot(g,'phonecat')
    a0=len(ST()['queue']);g.click('.hits .hit .btn >> nth=2');g.wait_for_timeout(900);ok('แขกเพิ่มเพลงจากหมวด',len(ST()['queue'])==a0+1);g.click('.chips button:text-is("เพลงปีใหม่")');g.wait_for_timeout(400);ok('สลับหมวดได้',g.locator('.hits .hit').count()==14)
    g.fill('#find','ปีใหม่');g.wait_for_timeout(900);ok('พิมพ์ชื่อหมวดก็เจอเพลง',g.locator('.hits .hit').count()>=14);ok('มือถือไม่ล้น',g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    N=json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(B+'/n'));ok('ไม่ใช้โควตาค้นหาเลย',N['search']==0)
    c2=b.new_context(viewport={'width':420,'height':800},locale='th-TH');w=c2.new_page();w.on('pageerror',lambda e:errs.append(str(e)));w.goto(L+'/control');w.wait_for_timeout(1500);w.click('[data-k=find]') if w.locator('[data-k=find]').first.is_visible() else 0;w.wait_for_timeout(700)
    w.click('[data-cat=r-fun]');w.wait_for_timeout(400);a0=len(ST()['queue']);w.click('button:text-is("ใส่คิวทั้งหมวด")');w.wait_for_timeout(900);ok('หน้าควบคุมเดิมใส่คิวทั้งหมวดได้',len(ST()['queue'])>=a0+8)
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
