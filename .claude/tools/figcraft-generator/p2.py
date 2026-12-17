from ui import *
from p1 import *
HT=['Overview','Proxy','Locations','SSL','Access & Security','Presets','Logs','Config']
def hostpage(tab,body,sub='Reverse proxy · http://127.0.0.1:3000',h=1024):
    st=F('st',[status('Enabled','ok'),btn('Disable','secondary',small=True),btn('Delete','dangerL','trash',True)],d='H',gap=10,cross='C')
    return page('Hosts','app.example.com',sub,[st],body,h,back='Hosts',tabsrow=tabs(HT,tab),gap=20)
def hd_overview():
    s1=card('Summary',[kv('Type','Reverse proxy'),kv('Upstream',mono('http://127.0.0.1:3000')),kv('Domain names','app.example.com, www.example.com'),kv('SSL',badge('Let\'s Encrypt · 62d left','ok')),kv('Config file',mono('sites-available/app.example.com',fw=True)),kv('Managed by','GoNix')],name='summary')
    feats=[('Maintenance mode','Off','tool','Serve a 503 page; your own IPs still get through'),('Redirect','Off','arrow-right','Redirect this whole domain'),('WebSocket','On','plug-connected','Upgrade and Connection headers'),('Presets','3 active','wand','Security headers, HSTS, sensitive files'),('Access list','None','key','HTTP Basic Auth'),('IP rules','office (allow)','shield-lock','Allow or block by IP'),('Country access','None','flag','Allow or block countries'),('Rate limit','api','gauge','Requests per client'),('Error pages','custom-502','file-alert','Your own HTML for 502, 503, 504')]
    rows=[]
    for i,(t,v,ic,d) in enumerate(feats):
        if ic=='tool':ic='alert-triangle'
        rows.append(F('Feature/'+t,[F('i',[I(ic,18,IND)],d='H',w=36,h=36,r=9,fill=INDL,main='C',cross='C'),F('t',[T(t,14,600,TX),T(d,12,400,MU)],d='V',gap=1,fw=True),T(v,13,500,MU),I('chevron-right',16,MU2)],d='H',gap=14,pad=[12,16],cross='C',fw=True,stroke=None if i==len(feats)-1 else '#F0F1F4',sides='b'))
    s2=card('Configure',[F('l',rows,d='V',fw=True)],pad=0,gap=0,name='features')
    s2.ch[0].pad=[18,24,12,24] if False else 0
    return hostpage('Overview',[F('cols',[s2,F('side',[s1,card('Adopt, backup, view',[*[(lambda b:(setattr(b,'fw',True),b)[1])(x) for x in (btn('View configuration','secondary','eye'),btn('Backup / restore','secondary','history'),btn('Adopt host','secondary','link'))]],name='tools',w=None)],d='V',gap=16,w=420)],d='H',gap=16,fw=True)],h=1100)
def hd_proxy():
    return hostpage('Proxy',[card('Proxy configuration','' and None or [F('r',[field('Upstream host / IP','127.0.0.1'),field('Port','3000',w=140)],d='H',gap=12,fw=True),F('r2',[F('f',[T('Protocol',13,600,'#374151'),seg(['http','https'],'http')],d='V',gap=6,fw=True),F('f',[T('HTTP version to upstream',13,600,'#374151'),seg(['1.0','1.1'],'1.1')],d='V',gap=6,fw=True)],d='H',gap=12,fw=True),F('t',[field('Connect timeout','60s'),field('Read timeout','60s'),field('Send timeout','60s')],d='H',gap=12,fw=True),field('Max body size','50m',hint='client_max_body_size'),srow('WebSocket support','Upgrade, Connection and proxy_http_version',toggle(True)),srow('Forwarded headers','Host, X-Real-IP, X-Forwarded-For, X-Forwarded-Proto',toggle(True),True),F('b',[btn('Discard','secondary'),btn('Save changes','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='proxy')],h=1000)
def hd_locations():
    cols=[('Path',200),('Type',140),('Target',None),('',90)]
    rows=[[mono('/',TX,14),'Proxy',mono('http://127.0.0.1:3000'),rowacts('pencil','trash')],[mono('/api/',TX,14),'Proxy',mono('http://127.0.0.1:4000'),rowacts('pencil','trash')],[mono('/ws/',TX,14),'Proxy',mono('http://127.0.0.1:3001 (WebSocket)'),rowacts('pencil','trash')],[mono('~ \\.php$',TX,14),'Custom block',mono('hand-written directives'),rowacts('pencil','trash')]]
    return hostpage('Locations',[F('b',[T('Extra paths on this host. The first one is the host itself.',14,400,MU,fw=True),btn('Add custom path','secondary','plus'),btn('Add path','primary','plus')],d='H',gap=10,cross='C',fw=True),table(cols,rows,56)],h=800)
def hd_ssl():
    certs=[('app.example.com','Let\'s Encrypt','62d left','ok',True),('*.example.com','GoNix','41d left','ok',False),('app.example.com (custom)','Custom','Expired','bad',False)]
    cc=[F('Cert/'+n,[radio(on),F('t',[T(n,14,600,TX),T(s,12,400,MU)],d='V',gap=1,fw=True),badge(e,k)],d='H',gap=12,pad=14,fill='#F5F7FF' if on else WH,stroke=IND if on else BD,r=10,cross='C',fw=True) for n,s,e,k,on in certs]
    return hostpage('SSL',[card('SSL configuration',[srow('Enable SSL','Serve this host over HTTPS',toggle(True)),T('Certificate',13,600,'#374151'),F('c',cc,d='V',gap=8,fw=True),srow('HTTP/2','',toggle(True)),srow('HTTP/3 (QUIC)','Offered only when your nginx build supports it',toggle(False)),srow('Redirect HTTP to HTTPS','',toggle(True),True),F('b',[btn('Get wildcard certificate','secondary','certificate'),btn('Save changes','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='ssl')],h=1000)
def hd_security():
    def blk(title,desc,sel,icon):
        return card(title,[F('r',[select(sel,360),btn('Manage lists','ghost',small=True)],d='H',gap=12,cross='C',fw=True)],desc=desc,name=title)
    return hostpage('Access & Security',[blk('Access list','HTTP Basic Auth for the host or a location','None','key'),blk('IP access rules','Allow or block clients by IP or CIDR','office (allow)','shield-lock'),blk('Country access','Allow or block countries (GeoIP)','None','flag'),blk('Rate limit','Limit requests and connections per client','api','gauge'),blk('Error pages','Map HTTP errors to your own HTML','custom-502','file-alert'),card('Satisfy mode',[srow('IP or password (satisfy any)','Visitors pass when either the IP rule or Basic Auth matches',toggle(False),True)],pad=[8,24],gap=0,name='satisfy')],h=1100)
def hd_presets():
    ps=[('Security headers','X-Frame-Options, X-Content-Type-Options, Referrer-Policy',True),('HSTS','Force HTTPS in browsers for a year',True),('Gzip compression','Compress text responses',False),('Static asset caching','Long cache headers for images, CSS and JS',False),('Proxy caching','Cache upstream responses on disk',False),('Block sensitive files','.git, .env, backups, dotfiles',True),('Block bad bots','Refuse well-known abusive user agents',False)]
    return hostpage('Presets',[card('Presets','',desc=None,name='presets') if False else card('One-click presets',[srow(t,d,toggle(o),i==len(ps)-1) for i,(t,d,o) in enumerate(ps)],pad=[8,24],gap=0,name='presets')],h=900)
def hd_logs():
    ls=[('12:04:11','502','GET','/api/orders','203.0.113.8','#DC2626'),('12:04:02','200','GET','/','198.51.100.4','#16A34A'),('12:03:52','500','POST','/api/checkout','198.51.100.23','#DC2626'),('12:03:40','301','GET','/old','192.0.2.77','#2563EB'),('12:03:31','200','GET','/static/app.js','192.0.2.9','#16A34A'),('12:03:12','404','GET','/favicon.ico','203.0.113.50','#D97706')]
    rows=[F('log',[mono(a,MU,13,80),T(b,13,600,c,w=40),mono(m,'#374151',13,50),mono(p,TX,13,320,False),mono(ip,MU,13,fw=True),btn('Block IP','ghost',small=True)],d='H',gap=14,pad=[0,20],h=42,cross='C',fw=True,stroke='#F0F1F4',sides='b') for a,b,m,p,ip,c in [(x[0],x[1],x[2],x[3],x[4],x[5]) for x in ls]]
    return hostpage('Logs',[F('bar',[seg(['Access','Error'],'Access'),search('status:5xx  ip:  path:',340),btn('Summary','secondary','list-details'),btn('Live','secondary','player-play')],d='H',gap=12,cross='C',fw=True),F('log',rows,d='V',fill=WH,stroke=BD,r=12,clip=True,fw=True,shadow='s')],h=800)
def hd_config():
    code=['server {','    listen 443 ssl;','    http2 on;','    server_name app.example.com www.example.com;','    ssl_certificate     /etc/nginx/certs/app.example.com/fullchain.pem;','    ssl_certificate_key /etc/nginx/certs/app.example.com/privkey.pem;','    location / {','        proxy_pass http://127.0.0.1:3000;','        proxy_set_header Host $host;','    }','}']
    cb=F('code',[T(l,13,400,'#E5E7EB',w=900,name='line',mono=True) for l in code],d='V',gap=3,pad=20,fill='#111827',r=10,fw=True)
    bk=card('Backups',[F('r',[T('2026-12-17 12:01:44',14,400,TX,fw=True),mono('app.example.com.bak',MU),btn('Restore','secondary',small=True)],d='H',gap=12,cross='C',fw=True),F('r',[T('2026-12-16 09:30:02',14,400,TX,fw=True),mono('app.example.com.bak',MU),btn('Restore','secondary',small=True)],d='H',gap=12,cross='C',fw=True)],name='backups')
    return hostpage('Config',[card('Configuration',[cb],desc='Read-only view of the generated Nginx file',action=btn('Copy','secondary','copy',True),name='cfg'),bk],h=1000)
def host_modal_delete():
    return modal(hosts(),'Delete host?',[T('app.example.com and its configuration file will be removed. A backup is kept and the change is recorded in History.',14,400,MU,fw=True),callout('warn','This host is serving traffic','Visitors to app.example.com will get an error until you add it again.')],[btn('Cancel','secondary'),btn('Delete host','danger','trash')],w=480,y=260)
def host_modal_redirect():
    base=hostpage('Overview',[])
    return modal(base,'Redirect configuration','' and [] or [field('Redirect to','https://example.com/new',hint='A domain or a URL'),T('Status code',13,600,'#374151'),seg(['301','302','307','308'],'301'),srow('Keep the requested path and query string','/blog?id=5 stays /blog?id=5',toggle(True),True)],[btn('Cancel','secondary'),btn('Save redirect','primary','check')],w=520,sub='Send this whole domain somewhere else.',y=200)
def host_modal_aliases():
    base=hostpage('Overview',[])
    tag=lambda t:F('chip/'+t,[T(t,13,500,INDD),I('x',12,INDD)],d='H',gap=6,pad=[6,10],fill=INDL,r=999,cross='C')
    return modal(base,'Domain names',[F('chips',[tag('app.example.com'),tag('www.example.com'),tag('app.example.org')],d='H',gap=8,wrap=True),field('Add a name','shop.example.net',ph=True,hint='One host can serve several names'),],[btn('Cancel','secondary'),btn('Save','primary','check')],w=520,y=220)
def host_modal_maint():
    base=hostpage('Overview',[])
    return modal(base,'Maintenance mode',[srow('Serve a 503 page','Visitors see a maintenance page instead of the app',toggle(True)),field('Let these IPs through','203.0.113.8, 198.51.100.0/24',hint='Your own IPs keep seeing the real site'),field('Retry-After (seconds)','3600')],[btn('Cancel','secondary'),btn('Apply','primary','check')],w=520,y=200)
