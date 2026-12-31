# เพลงสำรองเที่ยงคืนเมื่อเน็ตหลุด: ทำนอง Auld Lang Syne ซึ่งเป็นเพลงพื้นบ้านสาธารณะ เรียบเรียงและสังเคราะห์เองทั้งหมด: python3 sound/tune.py
import os
from make import *
B=60/116 # หนึ่งจังหวะ
# ทำนองคีย์ F (โน้ต, จังหวะ) เริ่มด้วยจังหวะยก
V=[(60,1),(65,1.5),(65,.5),(65,1),(69,1),(67,1.5),(65,.5),(67,1),(69,1),(65,1.5),(65,.5),(69,1),(72,1),(74,3),(74,1),(72,1.5),(69,.5),(69,1),(65,1),(67,1.5),(65,.5),(67,1),(69,1),(65,1.5),(62,.5),(62,1),(60,1),(65,3)]
C=[(74,1),(72,1.5),(69,.5),(69,1),(65,1),(67,1.5),(65,.5),(67,1),(74,1),(72,1.5),(69,.5),(69,1),(72,1),(74,3),(77,1),(72,1.5),(69,.5),(69,1),(65,1),(67,1.5),(65,.5),(67,1),(69,1),(65,1.5),(62,.5),(62,1),(60,1),(65,3)]
F,C7,BB,DM=(41,(53,57,60,65)),(36,(52,58,60,67)),(34,(53,58,62,65)),(38,(53,57,62,65))
H=[F,C7,F,BB,F,C7,None,F] # None = Dm แล้ว C7 ครึ่งห้อง
def tune():
    n=1+32*4+4; m=np.zeros((int((n*B+3)*SR),2)); at=lambda b:b*B
    def pad(ch,b,l,g):
        d=l*B+.15; y=sum(saw(mid(q),d,4) for q in ch[1]); t=T(d); e=np.minimum(1,t/.05)*np.minimum(1,(d-t)/.15); put(m,np.stack([lp(y[:,c],2400) for c in(0,1)],1)*e[:,None],at(b),g)
        for k in range(int(l)): # เบสเด้ง
            t=T(.9*B); f=mid(ch[0]+(12 if k%2 else 0)); put(m,(np.sin(2*np.pi*f*t)+.4*np.sin(4*np.pi*f*t))*np.exp(-t*4),at(b+k),.42)
    for r in range(2):
        for s,mel in enumerate((V,C)):
            b0=1+r*64+s*32; b=b0-1
            for q,l in mel:
                d=l*B*.96
                put(m,horn((q,q+12) if r or s else (q,),max(.3,d),700,4200),at(b),.34,-.1)
                if r: put(m,bell(q+12,1.6),at(b),.10,.35)
                b+=l
            for i,ch in enumerate(H):
                w=b0+i*4
                if ch: pad(ch,w,4,.05+.02*r)
                else: pad(DM,w,2,.05+.02*r); pad(C7,w+2,2,.05+.02*r)
                for k in range(4):
                    put(m,drum(60,.5),at(w+k),.36)
                    if k%2: x=T(.22); put(m,bp(noise(.22),1200,7000)*np.exp(-x*22),at(w+k),.16)
                    x=T(.07); put(m,hp(noise(.07),7000)*np.exp(-x*60),at(w+k+.5),.09,.3)
            x=T(2.); put(m,hp(noise(2.),3500)*np.exp(-x*2.2),at(b0),.12) # ฉาบต้นท่อน
    put(m,horn((53,60,65,69,72,77),2.6,900,4500),at(1+128),.4); put(m,drum(60,1.4),at(1+128),.6)
    return verb(m,1.8,.18,6500)[:len(m)]
if __name__=='__main__':
    x=master(tune())*.8; n=int(1.2*SR); x[-n:]*=np.linspace(1,0,n)[:,None]; print(len(x)/SR,np.sqrt((x**2).mean()))
    save(x,os.path.join(os.path.dirname(os.path.abspath(__file__)),'../web/assets/sfx/syne.ogg'),'-c:a','libopus','-b:a','80k')
