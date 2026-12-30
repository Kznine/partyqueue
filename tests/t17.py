# แก้หมวดพร้อมใช้ สร้างหมวดเอง และแขกเห็นหมวดนั้น อัปเดตแล้วเพลย์ลิสต์เดิมอยู่ครบ
import json,urllib.request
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
    D='/api/sets/do';C=lambda i:[x for x in J('/api/ready')['cats'] if x['id']==i][0];V=lambda i:[x['vid'] for x in C(i)['songs']]
    P(D,{'do':'new','name':'ของเดิม','vid':'demoSong000'});p.reload();p.wait_for_timeout(1500);p.click('#nav [data-k=home]');p.wait_for_timeout(500);shot(p,'home')
    say=lambda v:(p.fill('#askv',v),p.click('#ask .btn.go'),p.wait_for_timeout(1000))
    p.click('#v-home [data-cat=r-kpop]');p.wait_for_timeout(700);n0=len(V('r-kpop'));shot(p,'kpop')
    p.click('#v-list .hit:nth-child(2) [aria-label^="เอาออกจากหมวด"]');p.wait_for_timeout(900);ok('เอาเพลงออกจากหมวดพร้อมใช้ได้',len(V('r-kpop'))==n0-1 and p.locator('#v-list .hit').count()==n0-1)
    p.click('#v-list button:text-is("เปลี่ยนชื่อ")');say('เคป็อปของเก่ง');ok('เปลี่ยนชื่อหมวดได้',p.inner_text('#lhead h1')=='เคป็อปของเก่ง' and 'ปรับแล้ว' in p.inner_text('#lhead'))
    p.click('#v-list button:text-is("เพิ่มเพลง")');say('https://youtu.be/demoSong004?t=3');ok('เพิ่มเพลงด้วยลิงก์',V('r-kpop')[-1]=='demoSong004' and p.locator('#v-list .hit').count()==n0);shot(p,'edited')
    p.click('#nav [data-k=home]');p.wait_for_timeout(500);p.click('#v-home .newcat');say('คืนนี้เต้นยาว');ok('สร้างหมวดใหม่แล้วเปิดให้ใส่เพลง',p.inner_text('#lhead h1')=='คืนนี้เต้นยาว' and 'หมวดของคุณ' in p.inner_text('#lhead'));shot(p,'newcat')
    my=J('/api/sets')['sets'][0]['id'];G=b.new_context(viewport={'width':390,'height':844},locale='th-TH',is_mobile=True,has_touch=True);g=G.new_page();g.on('pageerror',lambda e:errs.append(str(e)));g.goto(ST()['url']+'/');g.wait_for_timeout(900)
    if g.is_visible('#name'): g.fill('#name','พี่ต้น');g.click('#join .btn.go')
    g.wait_for_selector('.moods');g.wait_for_timeout(600);ok('หมวดว่างยังไม่ขึ้นให้แขก',not g.locator(f'[data-cat="{my}"]').count() and not g.locator('.newcat').count())
    p.click('#v-list button:text-is("เพิ่มเพลง")');say('ไม่ใช่ลิงก์');ok('ลิงก์ผิดไม่เพิ่ม',not p.locator('#v-list .hit').count());p.click('#v-list button:text-is("เพิ่มเพลง")');say('https://www.youtube.com/watch?v=demoSong005&list=x');ok('ใส่เพลงในหมวดใหม่ '+str(V(my))+p.inner_text('#v-list')[:200].replace('\n',' '),V(my)==['demoSong005'])
    p.evaluate('fetch("/api/settings/set",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"key",value:"GOODKEY"})})');p.wait_for_timeout(700);p.click('#nav [data-k=find]');p.wait_for_timeout(500);p.fill('#find','ทะเล');p.press('#find','Enter');p.wait_for_timeout(1500);shot(p,'find');p.click('.cards .card [aria-label^="ใส่หมวดหรือเพลย์ลิสต์"]');p.wait_for_timeout(500);shot(p,'pick');x=p.inner_text('#pickl');p.click('#pickl button:text-is("ไทยแดนซ์")');p.wait_for_timeout(1000);ok('ใส่หมวดจากผลค้นหา','คืนนี้เต้นยาว' in x and 'ของเดิม' in x and C('r-tdance').get('mod') and V('r-tdance')[-1].startswith('demoSong'))
    g.reload();g.wait_for_selector('.moods');g.wait_for_timeout(700);shot(g,'phone');g.click(f'[data-cat="{my}"]');g.wait_for_timeout(500);ok('แขกเห็นหมวดใหม่และชื่อที่แก้',g.locator('.hits .hit').count()==1 and 'เคป็อปของเก่ง' in g.inner_text('body') and 'ของเดิม' not in g.inner_text('body'));ok('มือถือไม่ล้น',g.evaluate('document.documentElement.scrollWidth<=innerWidth'))
    ok('แขกแก้หมวดไม่ได้',g.evaluate('fetch("/api/sets/do",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({do:"rename",id:"r-kpop",name:"x"})}).then(r=>r.status)') in (401,403))
    k=V('r-kpop');P(D,{'do':'queue','id':'r-kpop'});p.wait_for_timeout(700);s_=ST();ok('ใส่คิวตามที่แก้',[q['vid'] for q in [s_['now']]+s_['queue']]==k)
    p.wait_for_timeout(2500);a.kill();a.wait();a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.5);p.goto(L+'/control?app=1');p.wait_for_timeout(1500);print(k==V('r-kpop'),C('r-kpop')['name'],V(my),[z['name'] for z in J('/api/sets')['sets']]);ok('เปิดโปรแกรมใหม่แล้วยังอยู่ครบ',V('r-kpop')==k and C('r-kpop')['name']=='เคป็อปของเก่ง' and V(my)==['demoSong005'] and 'ของเดิม' in [z['name'] for z in J('/api/sets')['sets']])
    p.click('#nav [data-k=home]');p.wait_for_timeout(700);p.click('#v-home [data-cat=r-kpop]');p.wait_for_timeout(700);p.click('#v-list button:text-is("คืนค่าเดิม")');p.wait_for_timeout(300);p.click('#v-list button:text-is("คืนค่าเดิม")');p.wait_for_timeout(1000);ok('คืนค่าเดิมได้',C('r-kpop')['name']=='K-pop' and len(V('r-kpop'))==n0 and p.inner_text('#lhead h1')=='K-pop')
    p.click('#nav [data-k=home]');p.wait_for_timeout(700);p.click(f'#v-home [data-cat="{my}"]');p.wait_for_timeout(600);p.click('#v-list button:text-is("เลิกให้เป็นหมวด")');p.wait_for_timeout(900);ok('เลิกเป็นหมวดแต่เพลย์ลิสต์ยังอยู่',my not in [x['id'] for x in J('/api/ready')['cats']] and my in [x['id'] for x in J('/api/sets')['sets']])
    p.click('#nav [data-k=sets]');p.wait_for_timeout(700);shot(p,'library');p.click('#bring');say('https://www.youtube.com/watch?v=demoSong001&list=PLmine&index=2');p.wait_for_timeout(900);z=J('/api/sets')['sets'][0];ok('วางลิงก์เพลย์ลิสต์แล้วได้เพลย์ลิสต์ในคลัง',z['name']=='ปาร์ตี้ของเก่ง' and [x['vid'] for x in z['songs']]==['demoSong001','demoSong002','demoSong003'] and p.inner_text('#lhead h1')=='ปาร์ตี้ของเก่ง');shot(p,'import')
    urllib.request.build_opener(urllib.request.ProxyHandler({})).open(B+'/plmore').read();k=len(J('/api/sets')['sets']);r=P(D,{'do':'import','url':'youtube.com/playlist?list=PLmine'});z=J('/api/sets')['sets'];ok('ลิงก์เดิมเติมเพลงใหม่ ไม่สร้างซ้ำ '+str(r),r['count']==1 and r['old'] and len(z)==k and len(z[0]['songs'])==4)
    ok('ลิงก์ที่ดึงไม่ได้บอกเหตุผล',all('error' in P(D,{'do':'import','url':u}) for u in ('https://www.youtube.com/playlist?list=PLprivate','https://www.youtube.com/playlist?list=WL','https://www.youtube.com/watch?v=demoSong001','https://evil.example/?list=PLmine')) and len(J('/api/sets')['sets'])==k)
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
