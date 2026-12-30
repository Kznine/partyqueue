# หน้ามือถือแขก: เพิ่ม เลิกทำ ดูว่าอีกกี่เพลงถึงคิว ปุ่มใหญ่พอ ไม่ล้นจอ และเจ้าของงานคุมเพลงได้
import json,urllib.request
import subprocess,os,shutil,time,sys,base64,io
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/kqd',ignore_errors=True)
m=subprocess.Popen([sys.executable,'/home/claude/test/mock.py'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);time.sleep(.8)
B='http://127.0.0.1:9900';E=dict(os.environ,KQ_DATA='/tmp/kqd',KQ_NO_BROWSER='1',KQ_API=B+'/api',KQ_OEMBED=B+'/oembed',KQ_IMG=B+'/img',KQ_LRC=B+'/lrc',KQ_GH=B+'/gh',NO_PROXY='*')
lg=open('/tmp/kq.log','w');a=subprocess.Popen(['/tmp/kq'],env=E,stdout=lg,stderr=lg);time.sleep(1.2);L='http://localhost:8080';F=[0]
def ok(n,c): print('PASS' if c else 'FAIL',n,flush=True);F[0]+=not c
def shot(p,n):
    b=p.screenshot(path=f'/tmp/w_{n}.png')
    if os.environ.get('SHOW'):
        from PIL import Image
        im=Image.open(io.BytesIO(b)).convert('RGB');im.thumbnail((500,1000));o=io.BytesIO();im.save(o,'JPEG',quality=78);open('/tmp/shots.txt','a').write(f'SHOT {n} {base64.b64encode(o.getvalue()).decode()}\n')
try:
  with sync_playwright() as pw:
    b=pw.chromium.launch(args=['--no-proxy-server','--no-sandbox']);errs=[]
    ho=b.new_context(viewport={'width':1200,'height':800},locale='th-TH').new_page();ho.goto(L+'/control');ho.wait_for_timeout(800);P=lambda p,u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d]);ST=lambda p:p.evaluate('import("/assets/app.js").then(m=>m.live.st)')
    P(ho,'/api/settings/set',{'do':'key','value':'GOODKEY'});U=ST(ho)['url']
    def phone(name,w=390,h=844,light=False,url=U):
        c=b.new_context(viewport={'width':w,'height':h},device_scale_factor=2,locale='th-TH',is_mobile=True,has_touch=True,color_scheme='light' if light else 'dark');p=c.new_page();p.on('pageerror',lambda e:errs.append(str(e)));p.goto(url+'/');p.wait_for_timeout(700);shot(p,'join') if name=='มายด์' else None;p.fill('#name',name);p.click('#join .btn.go');p.wait_for_selector('.moods');p.wait_for_timeout(900);return p
    BAD="""(()=>{const o=[];for(const e of document.querySelectorAll('button,a')){if(e.closest('.head,.chips,#join,dialog:not([open])'))continue;const r=e.getBoundingClientRect();if(r.width&&(r.height<43.5||r.width<43.5)&&!e.classList.contains('chan'))o.push((e.getAttribute('aria-label')||e.textContent).slice(0,30)+' '+Math.round(r.width)+'x'+Math.round(r.height))}if(document.documentElement.scrollWidth>innerWidth)o.push('ล้น '+document.documentElement.scrollWidth);const n=document.querySelector('nav').getBoundingClientRect();if(n.bottom>innerHeight+1)o.push('เมนูตกจอ');return o})()"""
    good=lambda p,n:(lambda o:(print(o),ok('ปุ่มใหญ่พอและไม่ล้น '+n,not o)))(p.evaluate(BAD))
    g=phone('มายด์');g.wait_for_timeout(600);good(g,'หน้าแรก');shot(g,'home');ok('เห็นหมวดในจอแรก',g.locator('.moods').bounding_box()['y']<500)
    f=phone('พี่ต้น',light=True);[P(f,'/api/add',{'vid':'demoSong00%d'%i}) for i in (0,1)];g.wait_for_timeout(700);ok('แถบล่างบอกว่าใครร้อง','พี่ต้น กำลังร้อง' in g.inner_text('#mini'))
    g.fill('#find','ทะเล');g.press('#find','Enter');g.wait_for_selector('.card');g.wait_for_timeout(1200);good(g,'ผลค้นหา');shot(g,'results')
    k=g.locator('.card [data-s=add]').first;k.tap();g.wait_for_timeout(900);t=g.inner_text('#snack');print(t,g.inner_text('#mini'));ok('บอกว่าเพิ่มแล้วอยู่ลำดับไหน','ลำดับที่ 2' in t and 'อีก 3 เพลง' not in g.inner_text('#mini') and 'อีก 2 เพลงถึงคิวคุณ' in g.inner_text('#mini'));shot(g,'added')
    g.click('#snack .btn');g.wait_for_timeout(600);ok('เอาออกได้ทันที',len(ST(g)['queue'])==1 and g.is_hidden('#snack') and g.locator('.card [data-s=in]').count()+g.locator('.card [data-s=now]').count()<=1)
    k.tap();g.wait_for_timeout(700);g.click('#mini button');g.wait_for_timeout(700);ok('แตะแถบแล้วไปเนื้อร้อง',g.is_visible('#ly'))
    g.click('nav button:has-text("คิว")');g.wait_for_timeout(700);good(g,'คิว');print(g.inner_text('#turn'));ok('คิวบอกเวลารอ','นาที' in g.inner_text('#t3') and '2 เพลง' in g.inner_text('#t2'));shot(g,'queue')
    g.click('#meb');g.wait_for_timeout(600);good(g,'เมนู');shot(g,'menu');ok('แขกไม่เห็นหน้าควบคุม',g.is_hidden('#ctl'));g.click('#shut')
    P(ho,'/api/ctl',{'do':'next'});P(ho,'/api/ctl',{'do':'next'});g.wait_for_timeout(900);ok('ถึงคิวแล้วบอกชัด','ถึงคิวคุณแล้ว' in g.inner_text('#turn'));g.click('nav button:has-text("เลือกเพลง")');g.wait_for_timeout(500);ok('แถบเปลี่ยนสีเมื่อถึงคิว',g.locator('#mini.me').count()==1);g.click('.clear');g.wait_for_timeout(900);ok('ล้างคำค้นได้',g.locator('.moods').count()==1 and g.input_value('#find')=='')
    f.wait_for_timeout(300);shot(f,'light');f.click('[data-cat]');f.wait_for_timeout(800);good(f,'หมวด');n=f.evaluate("[...document.querySelectorAll('.hits .hit')].filter(e=>e.getBoundingClientRect().bottom<document.querySelector('#mini').getBoundingClientRect().top).length");print('เห็น',n);ok('เห็นหลายเพลงต่อจอ',n>=4);shot(f,'cat')
    s=phone('จอเล็ก',320,568);good(s,'จอ 320');shot(s,'small');h=phone('เก่ง',url=L);h.click('#mini [aria-label="เพลงต่อไป"]');h.wait_for_timeout(600);ok('เจ้าของงานกดข้ามจากมือถือได้',ST(h)['now'] is None or ST(h)['now']['by']!='มายด์');good(h,'เจ้าของงาน')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
