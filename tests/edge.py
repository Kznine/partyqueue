# จำลองขอบเครือข่าย: ใส่หัว Cf-Ray และกักข้อมูลแบบสตรีมเหมือนลิงก์ชั่วคราวจริง
import http.client
from http.server import ThreadingHTTPServer,BaseHTTPRequestHandler
class H(BaseHTTPRequestHandler):
    def log_message(self,*a): pass
    def go(self):
        n=int(self.headers.get('Content-Length') or 0);b=self.rfile.read(n) if n else None
        c=http.client.HTTPConnection('127.0.0.1',8080,timeout=40);h=dict(self.headers);h['Cf-Ray']='x';h['Cf-Connecting-Ip']='203.0.113.9'
        try:
            c.request(self.command,self.path,b,h);r=c.getresponse();d=r.read()
        except Exception: self.send_error(530);return
        self.send_response(r.status)
        for k,v in r.getheaders():
            if k.lower() not in('transfer-encoding','content-length','connection'): self.send_header(k,v)
        self.send_header('Content-Length',str(len(d)));self.end_headers();self.wfile.write(d)
    do_GET=do_POST=go
ThreadingHTTPServer(('127.0.0.1',9911),H).serve_forever()
