# สร้างเสียงนับถอยหลังและเสียงพลุเองทั้งหมด ไม่ใช้เสียงของใคร: python3 sound/make.py แล้วได้ไฟล์ใน web/assets/sfx
# วินาทีที่ 15 ของ countdown คือเที่ยงคืนพอดี ต้องตรงกับ LEAD ใน eve.js
import numpy as np, subprocess, os, sys
from scipy.signal import butter, sosfilt, fftconvolve
SR=48000; LEAD=15.0; rng=np.random.default_rng(2570); T=lambda d: np.arange(int(d*SR))/SR
def bp(x,lo,hi,o=2): return sosfilt(butter(o,[lo,hi],'band',fs=SR,output='sos'),x)
def lp(x,f,o=2): return sosfilt(butter(o,f,'low',fs=SR,output='sos'),x)
def hp(x,f,o=2): return sosfilt(butter(o,f,'high',fs=SR,output='sos'),x)
def noise(d): return rng.standard_normal(int(d*SR))
def put(m,x,t,g=1.,pan=0.):
    i=int(round(t*SR)); x=x if x.ndim==2 else np.stack([x*np.cos((pan+1)*np.pi/4),x*np.sin((pan+1)*np.pi/4)],1)*1.414
    if i<0: x=x[-i:]; i=0
    n=min(len(x),len(m)-i)
    if n>0: m[i:i+n]+=g*x[:n]
def verb(x,d=2.2,wet=.25,dark=5000,pre=.02):
    n=int(d*SR); e=np.exp(-6.9*np.arange(n)/n); out=np.zeros((len(x)+n+int(pre*SR),2)); out[:len(x)]+=x
    for c in(0,1):
        ir=lp(hp(noise(d),180),dark)*e; ir/=np.sqrt((ir**2).sum()); w=fftconvolve(x[:,c],ir); out[int(pre*SR):int(pre*SR)+len(w),c]+=wet*w
    return out
mid=lambda n: 440*2**((n-69)/12)
def saw(f,d,v=6,det=.007): # เครื่องสายซ้อนหลายตัว เพี้ยนกันนิดเดียว
    t=T(d); y=np.zeros((len(t),2))
    for k in range(v):
        ff=f*(1+det*(k/(v-1)*2-1)); ph=rng.random(); x=np.zeros(len(t)); n=1
        while n*ff<9000 and n<40: x+=np.sin(2*np.pi*(n*ff*t+n*ph))/n; n+=1
        p=k/(v-1); y[:,0]+=x*np.sqrt(1-p*.8); y[:,1]+=x*np.sqrt(.2+p*.8)
    return y/v
def sweep(y,f0,f1,blocks=48): # กรองที่ค่อย ๆ เปิด
    out=np.zeros_like(y); n=len(y); sz=n//blocks+1; z=[np.zeros((2,2)),np.zeros((2,2))]
    for b in range(blocks):
        a=y[b*sz:(b+1)*sz]
        if not len(a): break
        s=butter(4,min(20000,f0*(f1/f0)**(b/(blocks-1))),'low',fs=SR,output='sos')
        for c in(0,1): out[b*sz:b*sz+len(a),c],z[c]=sosfilt(s,a[:,c],zi=z[c])
    return out
def tick(high): # กลไกนาฬิกาไม้กับโลหะ
    t=T(.16); f=(2350,3900,5600) if high else (1650,2900,4300); x=sum(np.sin(2*np.pi*q*t+i)*np.exp(-t*r)*a for i,(q,r,a) in enumerate(zip(f,(70,110,170),(1,.6,.35))))
    c=bp(noise(.16),1500,7500)*np.exp(-t*420)*.9; b=np.sin(2*np.pi*(320 if high else 240)*t)*np.exp(-t*55)*.7; x=x*.5+c+b; x[:24]*=np.linspace(0,1,24); return x
def tock(high): # สิบวินาทีสุดท้าย: หอนาฬิกาใหญ่ ทุ้มและก้อง
    d=1.5; t=T(d); f=(392,655,1010) if high else (294,492,760); x=sum(a*np.sin(2*np.pi*q*t)*np.exp(-t*r) for q,r,a in zip(f,(9,14,26),(1,.55,.3))); x+=1.3*np.sin(2*np.pi*(73.4 if high else 65)*t)*np.exp(-t*6)
    x+=bp(noise(d),900,3800)*np.exp(-t*190)*1.3; x[:48]*=np.linspace(0,1,48); return verb(np.stack([x,x],1),2.8,.6,3200,.035)
def drum(f=62,d=1.1,hit=.5): # กลองใหญ่
    t=T(d); ph=2*np.pi*np.cumsum(f*(1+1.5*np.exp(-t*28)))/SR; x=np.sin(ph)*np.exp(-t*4.6)+.45*np.sin(ph*1.59)*np.exp(-t*9); return np.tanh((x+hit*bp(noise(d),180,2600)*np.exp(-t*38))*1.5)
def horn(n,d,g0=350,g1=2200): # เครื่องเป่าทุ้ม ๆ แบบหนังตัวอย่าง
    y=sum(saw(mid(k),d,5,.005) for k in n); t=T(d); e=np.minimum(1,t/.05)*np.minimum(1,(d-t)/.25); y=np.tanh(sweep(y,g1,g0,24)*1.6); return y*e[:,None]
def cello(n): # โน้ตสั้น ๆ รัว ๆ
    y=saw(mid(n),.2,5,.006)+.5*saw(mid(n+12),.2,3,.006); t=T(.2); e=np.minimum(1,t/.008)*np.exp(-t*15); return np.stack([lp(y[:,c],2600) for c in(0,1)],1)*e[:,None]
def bell(n,d=3.2):
    t=T(d); f=mid(n); return sum(a*np.sin(2*np.pi*f*r*t)*np.exp(-t*k) for r,a,k in((1,1,1.4),(2.0,.6,2),(2.76,.4,3),(5.4,.22,5),(8.9,.1,8)))

def countdown():
    L=LEAD+4.5; Z=LEAD; dry=np.zeros((int(L*SR),2)); wet=np.zeros_like(dry); low=np.zeros_like(dry)
    # นาฬิกา: วินาทีละครั้งตรงกับเลขบนจอ ไม่เร่ง (ผู้ใช้ขอ) สิบวินาทีสุดท้ายเปลี่ยนเป็นเสียงทุ้มก้อง
    clock=np.zeros_like(dry)
    for k in range(int(Z)):
        if k<5: put(wet,tick(k%2==0),k,.95,-.25 if k%2 else .25)
        else: put(clock,tock(k%2==1),k,.50+.035*(k-5))
    # คอร์ด Dm Bb Gm A ไต่ขึ้นแล้วจบเป็น D ตอนเที่ยงคืน
    prog=[(0,5,(38,50,57,62)),(5,7.5,(34,46,58,62,65)),(7.5,10,(31,43,58,62,67)),(10,12.5,(38,50,62,65,69)),(12.5,15,(33,45,61,64,69,73))]
    for a,b,n in prog:
        d=b-a+.35; y=sum(saw(mid(q),d,6) for q in n); x=T(d); e=np.minimum(1,x/(1.6 if a==0 else .3))*np.minimum(1,(d-x)/.35); c0,c1=(260*(18**(q/Z)) for q in(a,b)); put(wet,sweep(y,c0,c1,30)*e[:,None],a,.12 if a==0 else .045+.11*(b/Z)**1.6)
    x=T(Z-.1); put(low,np.sin(2*np.pi*36.7*x)*(x/Z)**1.4*(1+.35*np.sin(2*np.pi*2*x)),0,.30) # เบสครางต่ำ
    # เครื่องสายรัวตั้งแต่สิบวินาทีสุดท้าย จังหวะคงที่ ดังขึ้นเรื่อย ๆ
    pat={5:(50,57,62,57),7.5:(46,53,58,53),10:(50,57,62,65),12.5:(57,61,64,69)}
    t=5.; i=0
    while t<Z-.12:
        b=max(q for q in pat if q<=t+1e-6); n=pat[b][i%4]+(12 if t>=12.5 else 0); s=.25; put(wet,cello(n),t,(.30+.5*((t-5)/10)**1.3)*(1.25 if i%4==0 else .85),.35*np.sin(i)); i+=1; t+=s
    # กลอง
    for s in range(10): put(wet,drum(58+s*.8),5+s,.30+.055*s)
    # แตรหนังตัวอย่าง: 10, 5 และ 3 2 1
    for a,n,d,g in((5,(26,38,45),2.3,.30),(10,(26,38,45,50),1.8,.36),(12,(28,40,47),.8,.32),(13,(29,41,48),.8,.36),(14,(33,45,52,57),.8,.42)): put(wet,horn(n,d),a,g)
    # เสียงพุ่งขึ้น แล้วเงียบวูบเดียวก่อนระเบิด
    d=7.88; x=T(d); r=np.stack([noise(d),noise(d)],1); r=sweep(np.stack([hp(r[:,c],300) for c in(0,1)],1),350,13000,80)*(((x/d)**2.6)[:,None]); put(wet,r,7,.21)
    f=220*2**(x/d*2.0); put(wet,(np.sin(2*np.pi*np.cumsum(f)/SR)+.5*np.sin(2*np.pi*np.cumsum(f*1.498)/SR))*(x/d)**3,7,.10)
    g=np.ones(len(dry)); a,b=int((Z-.12)*SR),int(Z*SR); g[a-960:a]=np.linspace(1,.04,960); g[a:b]=.04
    pre=(verb(wet,2.0,.30)[:len(dry)]+low+clock); pre*=g[:,None]; pre[b:]*=np.exp(-T(L-Z)*9)[:len(pre)-b,None]
    # เที่ยงคืน: กระหึ่มหนึ่งครั้ง แล้วรีบถอยให้เพลง
    m=np.zeros((int(L*SR),2)); x=T(3.2); ph=2*np.pi*np.cumsum(30+58*np.exp(-x*7))/SR; put(m,np.tanh(np.sin(ph)*np.exp(-x*1.9)*2.2),Z,.62)
    put(m,drum(50,1.6,1.),Z,.7); put(m,np.stack([hp(noise(3.),2200)*np.exp(-T(3.)*2.0) for _ in(0,1)],1),Z,.13) # ฉาบ
    y=sum(saw(mid(q),2.6,6) for q in(38,50,57,62,66,69,74)); x=T(2.6); put(m,sweep(y,6500,500,30)*(np.minimum(1,x/.006)*np.exp(-x*1.35))[:,None],Z,.24)
    for q,dt,p in((86,0,-.4),(90,.09,.4),(93,.18,-.2),(98,.27,.3)): put(m,bell(q),Z+dt,.075,p)
    m=verb(m,2.4,.28,8000)[:len(m)]; out=pre*.7+m*1.4; n=int(1.8*SR); out[-n:]*=(np.linspace(1,0,n)**1.5)[:,None]; return out

def firework(kind): # พลุไกล ๆ เน้นทุ้มนุ่ม ไม่แหลม
    d=2.6; t=T(d); m=np.zeros((len(t),2)); f=rng.uniform(44,60); ph=2*np.pi*np.cumsum(f*(1+1.2*np.exp(-t*22)))/SR
    put(m,np.sin(ph)*np.exp(-t*6),0,.8); put(m,lp(noise(d),rng.uniform(420,800))*np.exp(-t*rng.uniform(5,8)),0,1.5); put(m,bp(noise(d),700,2400)*np.exp(-t*20),0,.35)
    if kind: # ประกายแตกเปาะแปะ
        for _ in range(70 if kind==1 else 130):
            a=.18+rng.beta(1.6,2.6)*1.6; g=T(.02); put(m,bp(noise(.02),1800,6500)*np.exp(-g*rng.uniform(250,600)),a,rng.uniform(.08,.34)*np.exp(-(a-.2)*1.1),rng.uniform(-.8,.8))
    m=np.stack([lp(m[:,c],5200) for c in(0,1)],1); m=verb(m,2.4,.55,2600,.03)[:int(3.2*SR)]; n=int(.8*SR); m[-n:]*=np.linspace(1,0,n)[:,None]; return m
def norm(x,p): return x/np.abs(x).max()*p
def master(x): x=norm(x,1.); return norm(np.tanh(x*1.9),.89)
def save(x,p,*o): subprocess.run(['ffmpeg','-v','error','-y','-f','f32le','-ar',str(SR),'-ac','2','-i','-',*o,p],input=x.astype('<f4').tobytes(),check=True)
if __name__=='__main__':
    out=os.path.join(os.path.dirname(os.path.abspath(__file__)),'../web/assets/sfx'); os.makedirs(out,exist_ok=True)
    cd=master(countdown()); fw=[norm(firework(k),.8) for k in(0,1,0,2,1)]; save(cd,out+'/countdown.ogg','-c:a','libopus','-b:a','128k')
    for i,x in enumerate(fw): save(x,out+f'/boom{i+1}.ogg','-c:a','libopus','-b:a','72k')
    t=T(.09); save(norm(np.stack([(np.sin(2*np.pi*1250*t)*np.exp(-t*90)+.6*np.sin(2*np.pi*2700*t)*np.exp(-t*140)+.5*bp(noise(.09),1500,6000)*np.exp(-t*300))]*2,1),.7),out+'/peg.ogg','-c:a','libopus','-b:a','64k') # วงล้อ: หมุดกระทบ
    m=np.zeros((int(3*SR),2)) # วงล้อ: ได้ผลแล้ว
    for k,(a,q) in enumerate(((0,(62,66,69)),(.13,(66,69,74)),(.26,(69,74,78)),(.42,(62,69,74,78,81)))): put(m,horn(q,.16 if k<3 else 1.3,900,5000),a,.35); put(m,bell(q[-1]+12,1.8),a,.14,(-1)**k*.4)
    put(m,drum(66,1.0),.42,.5); put(m,hp(noise(1.6),4000)*np.exp(-T(1.6)*3),.42,.10); save(norm(verb(m,1.6,.25,7000)[:len(m)],.85),out+'/win.ogg','-c:a','libopus','-b:a','96k')
    if len(sys.argv)>1: # ตัวอย่างให้ฟังทั้งลำดับ พลุดังเท่าที่ใช้จริงเทียบกับเสียงนับ
        m=np.zeros((int(33*SR),2)); put(m,cd,0,.8); t=LEAD
        while t<30: a=t-LEAD; put(m,fw[rng.integers(5)]*rng.uniform(.6,1),t,.26); t+=(.32 if a<8 else .8)*rng.uniform(.6,1.5)
        n=int(2*SR); m[-n:]*=np.linspace(1,0,n)[:,None]; save(np.tanh(m*1.0)*.9,sys.argv[1],'-c:a','libmp3lame','-b:a','192k')
