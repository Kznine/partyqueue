import json,urllib.request,urllib.parse,urllib.error
from concurrent.futures import ThreadPoolExecutor
def f(l):
    c,v,t,a=l.rstrip('\n').split('|')
    try: d=json.load(urllib.request.urlopen('https://www.youtube.com/oembed?format=json&url='+urllib.parse.quote('https://www.youtube.com/watch?v='+v),timeout=20)); r='%s :: %s'%(d['author_name'],d['title'])
    except urllib.error.HTTPError as e: r='!! %d'%e.code
    except Exception as e: r='!! '+repr(e)
    return 'R %s %s | %s'%(c,v,r)
print('\n'.join(ThreadPoolExecutor(6).map(f,open('tests/cand.txt',encoding='utf8'))))
