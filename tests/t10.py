# ใส่เนื้อเองแล้วจับเวลาทีละท่อน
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
    P=lambda u,d:p.evaluate('([u,d])=>fetch(u,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(d)}).then(r=>r.json())',[u,d])
    LY=lambda:p.evaluate('fetch("/api/lyrics").then(r=>r.json())');ST=lambda:p.evaluate('import("/assets/app.js").then(m=>m.live.st)');pos=lambda:p.evaluate('import("/assets/app.js").then(m=>m.position())')
    P('/api/add',{'vid':'demoSong004'});P('/api/add',{'vid':'demoSong005'});p.wait_for_timeout(2500);p.click('#nav [data-k=ly]');p.wait_for_timeout(700)
    ok('ยังไม่มีเนื้อ ไม่มีปุ่มจับเวลา',LY()['status']=='none' and not p.is_visible('#tmgo'))
    T=['[ท่อนแรก]','ท่อนหนึ่งขึ้นต้น','ท่อนสองตามมา','ท่อนสามค่อยค่อย','ท่อนสี่จบเพลง'];p.fill('#own','\n'.join(T));p.click('#saveown');p.wait_for_timeout(700);ok('วางเนื้อแล้วมีปุ่มจับเวลา',LY()['status']=='plain' and p.is_visible('#tmgo'));shot(p,'paste')
    p.click('#tmgo');p.wait_for_timeout(1500);ok('เริ่มเพลงใหม่และข้ามป้ายชื่อท่อน',pos()<3 and 'ท่อนหนึ่งขึ้นต้น' in p.inner_text('#tmtap') and 'จาก 4' in p.inner_text('#tmtap'));shot(p,'timing')
    want=[pos()];p.keyboard.press('Space');p.wait_for_timeout(1500);want.append(pos());p.keyboard.press('Space');ok('Space ไม่หยุดเพลง',ST()['playing'])
    p.wait_for_timeout(900);p.click('#tmtap');p.wait_for_timeout(300);p.click('#tmback');p.wait_for_timeout(900);ok('ย้อนท่อนแล้วเพลงถอยให้','ท่อนสามค่อยค่อย' in p.inner_text('#tmtap b') and pos()<want[1]+.6)
    p.wait_for_timeout(2600);want.append(pos());p.keyboard.press('Space');p.wait_for_timeout(1200);want.append(pos());p.click('#tmtap');p.wait_for_timeout(300);ok('ครบแล้วบอกให้บันทึก','ครบทุกท่อน' in p.inner_text('#tmtap') and p.inner_text('#tmsave')=='บันทึก');p.click('#tmsave');p.wait_for_timeout(900)
    l=LY();got=[x['t'] for x in l['lines']];print(want,got);ok('เวลาที่ได้ตรงกับตอนกด',l['status']=='ok' and len(got)==4 and all(abs(g+.15-w)<.35 for g,w in zip(got,want)))
    ok('ออกจากโหมดจับเวลา',not p.is_visible('#tm') and p.is_visible('#taps'));p.click('#nav [data-k=np]');P('/api/ctl',{'do':'seek','value':got[3]+.3});p.wait_for_timeout(900);ok('เนื้อวิ่งตามเวลาที่จับ',p.inner_text('#npl [aria-current]').strip().startswith('ท่อนสี่'));shot(p,'run')
    # จับเวลาค้างไว้แล้วเพลงเปลี่ยน ยังบันทึกถูกเพลง
    p.click('#nav [data-k=ly]');p.wait_for_timeout(500);p.click('#tmgo');p.wait_for_timeout(900);[p.wait_for_timeout(100) for _ in range(40) if pos()>3];p.keyboard.press('Space');p.wait_for_timeout(700);p.keyboard.press('Space');P('/api/ctl',{'do':'next'});p.wait_for_timeout(1500);p.keyboard.press('Space');p.wait_for_timeout(300);ok('เพลงเปลี่ยนแล้วไม่นับต่อ','3 จาก 4' in p.inner_text('#tmtap'));p.click('#tmsave');p.wait_for_timeout(500);ok('บันทึกไม่ครบต้องยืนยัน',p.is_visible('#tm'));p.click('#tmsave');p.wait_for_timeout(900)
    ok('เพลงใหม่ไม่ได้เนื้อของเพลงเก่า',ST()['now']['vid']=='demoSong005' and LY()['status']=='none');P('/api/sets/do',{'do':'one','vid':'demoSong004'});p.wait_for_timeout(1500);l=LY();ok('เพลงเดิมได้เวลาที่จับไว้',l['status']=='ok' and len(l['lines'])==2)
    p.set_viewport_size({'width':390,'height':844});q=c.new_page();q.set_viewport_size({'width':390,'height':844});q.goto(L+'/control');q.wait_for_timeout(1500);q.click('[data-k=ly]');q.wait_for_timeout(600);q.click('#tmgo');q.wait_for_timeout(800);ok('มือถือไม่ล้น',q.evaluate("[...document.querySelectorAll('#tm button')].every(e=>{const r=e.getBoundingClientRect();return r.left>=0&&r.right<=innerWidth})"));shot(q,'phone_tm')
    ok('ไม่มี error '+str(errs[:3]),not errs);b.close()
finally: a.kill();m.kill()
print('FAILED',F[0])
