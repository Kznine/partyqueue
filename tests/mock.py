# จำลอง YouTube API, ภาพปก และ LRCLIB ด้วยเพลงสมมุติ
import json,io,hashlib,math
from http.server import ThreadingHTTPServer,BaseHTTPRequestHandler
from urllib.parse import urlparse,parse_qs
from PIL import Image,ImageDraw
T=[('คืนนี้ยังไม่กลับ - วงดาดฟ้า [Official MV]','ดาดฟ้า Official',222),('ทะเลข้างบ้าน - น้ำฝน ริมเล [Official MV]','น้ำฝน ริมเล',245),('หมุนไปกับฉัน - โซดาซ่า [Official MV]','โซดาซ่า Official',198),('ไฟกระพริบ - โซดาซ่า [Official MV]','โซดาซ่า Official',189),('มะม่วงเดือนห้า - ก้อง ทุ่งทอง','ทุ่งทอง Music',261),('ข้อความสุดท้าย - อิงฟ้า [Lyric Video]','อิงฟ้า',236),('ฝนตกที่ปากซอย - วงกันสาด','วงกันสาด',213),('ยิ้มให้กล้อง - อิงฟ้า','อิงฟ้า',207),('คืนนี้ยังไม่กลับ คาราโอเกะ (ตัดเสียงร้อง)','ร้องตามได้เลย',223),('คืนนี้ยังไม่กลับ Karaoke Version','คาราโอเกะ บ้านบ้าน',230),('ไฟกระพริบ คาราโอเกะ','ร้องตามได้เลย',190),('หมุนไปกับฉัน คาราโอเกะ','ร้องตามได้เลย',199),('ข้าวเหนียวสองห่อ - ก้อง ทุ่งทอง','ทุ่งทอง Music',230),('รถคันสุดท้าย - วงดาดฟ้า','ดาดฟ้า Official',252)]
T+=[('รวมเพลงฮิต โซดาซ่า ฟังต่อเนื่อง','คลังเพลงเพราะ',3600),('โซดาซ่า Full Album','คลังเพลงเพราะ',2400),('โซดาซ่า REACTION','คนรีวิว',300),('โซดาซ่า ท่อนฮุก','คลิปสั้น',30)]
V={}
CH={}
for i,(t,c,d) in enumerate(T):
    V['demoSong%03d'%i]=dict(t=t,c=c,d=d,v=48_000_000//(i+1),e=i!=7)
R={s['vid']:dict(t=s['title']+' - '+s['channel'],c=s['channel'],d=200+i,v=900+i,e=True) for i,s in enumerate(s for r in json.load(open('/home/claude/app/ready.json',encoding='utf8')) for s in r['songs']) if s['vid']!='VHRxqJlu6Cc'} # ตัวที่หายไปแทนคลิปที่ถูกลบ
# วงเยอะ: ผลค้นหลายหน้า ปนคลิปที่ไม่ใช่เพลง และคาราโอเกะที่ลงผิดหมวด
M={'manySong%03d'%i:dict(t='เพลงที่ %d - วงเยอะ'%i+(' คาราโอเกะ' if i%10==3 else ' แสดงสด' if i%10==6 else ''),c='วงเยอะ Official' if i%3==0 else 'ร้องตามได้เลย' if i%10==3 else 'ช่องเพลงดี',d=200+i%60,v=9_000_000//(i+1),e=True,cat='24' if i%10 in(3,) else '20' if i%10==5 else '10',topic=['Music'] if i%10!=5 else ['Video_game_culture']) for i in range(170)}
def cid(c): return 'UC'+hashlib.md5(c.encode()).hexdigest()[:22]
def vid(k):
    x=V.get(k) or M.get(k) or R[k];return {'id':k,'snippet':{'title':x['t'],'channelTitle':x['c'],'categoryId':x.get('cat') or ('24' if 'REACTION' in x['t'] else '10'),'channelId':cid(x['c'])},'topicDetails':{'topicCategories':['https://en.wikipedia.org/wiki/'+g for g in x['topic']] if 'topic' in x else ['https://en.wikipedia.org/wiki/Music']+(['https://en.wikipedia.org/wiki/Pop_music'] if x['d']%2 else ['https://en.wikipedia.org/wiki/Rock_music'])},'contentDetails':{'duration':'PT%dM%dS'%divmod(x['d'],60)},'statistics':{'viewCount':str(x['v'])},'status':{'embeddable':x['e']},'player':{'embedWidth':'1920','embedHeight':'803' if k=='demoSong000' else '1080'}}
LY=['คืนนี้เพลงยังไม่จบ','ไฟทุกดวงยังรอเธออยู่','ขยับเข้ามาใกล้ใกล้','ร้องให้ดังกว่าเมื่อวาน','เดี๋ยวพรุ่งนี้ค่อยว่ากัน','อยากให้คืนนี้ยาวนานกว่าทุกคืนที่เราเคยนั่งมองดาวด้วยกันบนดาดฟ้าตึกเก่าหลังนั้น','ลมบนดาดฟ้าพัดเบาเบา','คืนนี้ยังไม่กลับ']
LRC='\n'.join('[%02d:%05.2f] %s'%(int((3+i*4.2)//60),(3+i*4.2)%60,LY[i%8]) for i in range(48))
PAL=[('#FF7A6B','#FFDD2D','#D9418C','#7A2BC4'),('#19B5D8','#FFFFFF','#1579D0','#1C46B8'),('#7A2BC4','#FF9EC2','#5A1CA0','#3C1384'),('#FF9EC2','#FFFFFF','#FF6FA0','#C93A86'),('#FFB02E','#FFF3B0','#FF7A3D','#D94A4A'),('#2BC4A0','#FFF3B0','#1C9A8A','#136B78')]
def art(k):
    p=PAL[(int(k[-3:]) if k[-3:].isdigit() else 0)%len(PAL)];im=Image.new('RGB',(640,360),p[0]);d=ImageDraw.Draw(im);d.ellipse((366,76,514,224),fill=p[1])
    for y,a,ph,c in((236,26,0,p[2]),(282,18,1.6,p[3])): d.polygon([(x,y+a*math.sin(x/70+ph)) for x in range(0,641,8)]+[(640,360),(0,360)],fill=c)
    b=io.BytesIO();im.save(b,'JPEG',quality=90);return b.getvalue()
N={'search':0}
Q={'out':False}
NET={'off':False} # จำลองเน็ตหลุดสำหรับภาพจาก YouTube
GH={'v':'','bad':''}
class H(BaseHTTPRequestHandler):
    def log_message(self,*a): pass
    def do_GET(self):
        u=urlparse(self.path);q={k:v[0] for k,v in parse_qs(u.query).items()};p=u.path
        def out(o,c=200,t='application/json'):
            b=o if isinstance(o,bytes) else json.dumps(o,ensure_ascii=False).encode();self.send_response(c);self.send_header('Content-Type',t);self.send_header('Content-Length',str(len(b)));self.end_headers();self.wfile.write(b)
        if p.startswith('/api/') and self.headers.get('X-Goog-Api-Key')!='GOODKEY': return out({'error':{'message':'bad','errors':[{'reason':'badRequest'}],'details':[{'reason':'API_KEY_INVALID'}]}},400)
        if p=='/quota': Q['out']='on' in q;return out(Q)
        if p=='/api/search' and Q['out']: return out({'error':{'message':'quota','errors':[{'reason':'quotaExceeded'}]}},403)
        if p=='/api/search':
            N['search']+=1;N['q']=q['q'];w=[x for x in q['q'].lower().split() if x[0]!='-' and x not in('เพลงไทย','ฮิต','official','mv','เพลงลูกทุ่ง','หมอลำ')]
            l=[k for k,x in V.items() if all(a in (x['t']+x['c']).lower() for a in w)] or ([] if 'zzz' in q['q'] else list(V))
            if 'วงเยอะ' in q['q']:
                l=[k for k,x in M.items() if all(a in x['t'].lower() for a in w if a!='วงเยอะ')]
            if q.get('videoCategoryId'): l=[k for k in l if vid(k)['snippet']['categoryId']==q['videoCategoryId']]
            a=int(q.get('pageToken','P0')[1:]);n=a+int(q['maxResults']);return out({'items':[{'id':{'videoId':k}} for k in l[a:n]],**({'nextPageToken':'P%d'%n} if n<len(l) else {})})
        if p=='/api/videos': return out({'items':[vid(k) for k in (list(V)[2:8] if 'chart' in q else q['id'].split(',')) if k in V or k in R or k in M]})
        if p=='/api/channels': return out({'items':[{'snippet':{'title':'ร้องตามได้เลย'},'contentDetails':{'relatedPlaylists':{'uploads':'UUxx'}}}]})
        if p=='/api/playlists': return out({'items':[{'snippet':{'title':'ปาร์ตี้ของเก่ง'}}] if q['id']=='PLmine' else []})
        if p=='/api/playlistItems' and q['playlistId']=='PLmine': return out({'items':[{'contentDetails':{'videoId':'demoSong%03d'%k}} for k in ([1,2,3,3,7] if N.setdefault('pl',0)==0 else [1,2,3,4])]})
        if p=='/api/playlistItems': return out({'items':[{'contentDetails':{'videoId':k}} for k in (list(V)[8:12] if q['playlistId']=='UUxx' else [k for k in V if 'UU'+cid(V[k]['c'])[2:]==q['playlistId']]+[k for k in M if 'UU'+cid(M[k]['c'])[2:]==q['playlistId']][:50])]})
        if p=='/oembed':
            k=q['url'][-11:];return out({'title':V[k]['t'],'author_name':V[k]['c']} if k in V else {},200 if k in V else 404)
        if p=='/net': NET['off']='off' in q;return out(NET)
        if p.startswith('/img/') and NET['off']: return out({},503)
        if p.startswith('/img/'): return out(art(p.split('/')[2]),200,'image/jpeg')
        if p=='/lrc/search':
            s=q.get('q') or q.get('track_name','');r=[]
            if 'คืนนี้' in s: r=[dict(id=1,trackName='คืนนี้ยังไม่กลับ',artistName='วงดาดฟ้า',duration=222,plainLyrics='x',syncedLyrics=LRC),dict(id=2,trackName='คืนนี้ยังไม่กลับ',artistName='คนละวง',duration=100,plainLyrics='เนื้อเพลงอื่น\nบรรทัดสอง',syncedLyrics='')]
            if 'ทะเล' in s: r=[dict(id=3,trackName='ทะเลข้างบ้าน',artistName='น้ำฝน ริมเล',duration=245,plainLyrics='\n'.join(LY*3),syncedLyrics=None)]
            if 'หมุน' in s: r=[dict(id=4,trackName='หมุนไปกับฉัน',artistName='โซดาซ่า',duration=198,plainLyrics='x',syncedLyrics=LRC)]
            return out(r)
        if p=='/plmore': N['pl']=1;return out({})
        if p=='/n': return out(N)
        if p.startswith('/gh/repos/Kznine/partyqueue/') and GH['v']: return out({'tag_name':'v'+GH['v'],'assets':[{'name':'PartyQueue.zip','digest':'sha256:'+(GH['bad'] or hashlib.sha256(open('/tmp/rel.zip','rb').read()).hexdigest()),'browser_download_url':'http://127.0.0.1:9900/rel.zip'}]})
        if p=='/rel.zip': return out(open('/tmp/rel.zip','rb').read(),200,'application/zip')
        if p=='/ghset': GH.update(v=q.get('v',''),bad=q.get('bad',''));return out(GH)
        out({},404)
ThreadingHTTPServer(('127.0.0.1',9900),H).serve_forever()
