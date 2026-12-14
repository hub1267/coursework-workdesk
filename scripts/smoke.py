"""Read-only demo checks plus a short-lived sign-in, bound to localhost."""
import http.cookiejar,json,urllib.request
from pathlib import Path
base='http://127.0.0.1:8080'
for login in ['employee1','tech1','admin']:
    jar=http.cookiejar.CookieJar()
    browser=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
    def call(path,body=None):
        headers={'Content-Type':'application/json'}
        if body is not None:
            headers['X-CSRF-Token']=call('auth/csrf')['token']
        req=urllib.request.Request(base+'/api/v1/'+path,data=json.dumps(body).encode() if body is not None else None,headers=headers)
        with browser.open(req,timeout=10) as res:
            return json.loads(res.read() or 'null')
    user=call('auth/login',{'email':login+'@workdesk.test','password':Path('.demo-password').read_text().strip()})
    try:
        assert call('auth/me')['id']==user['id']
        print(user['role'],call('tickets')['pagination']['total_items'],call('dashboard')['assets'])
    finally:
        call('auth/logout',{})
