from ui import *
from p1 import *
from p2 import *
# ---- Certificates
def certs():
    cols=[('Domain',300),('Source',130),('Issuer',None),('Expires',170),('Status',140),('',44)]
    r=lambda d,src,iss,ex,st,k:[nm(d),badge(src,'ind' if src=='GoNix' else ('info' if src.startswith('Let') else 'gray')),iss,ex,badge(st,k,True),iconbtn('dots-vertical')]
    rows=[r('app.example.com',"Let's Encrypt","R11",'Feb 17, 2027','62 days left','ok'),r('*.example.com','GoNix',"Let's Encrypt (DNS-01)",'Jan 27, 2027','41 days left','ok'),r('api.example.com',"Let's Encrypt","R11",'Dec 26, 2026','9 days left','bad'),r('static.example.com','GoNix',"R11",'Mar 1, 2027','74 days left','ok'),r('shop.example.net','Custom','DigiCert','Nov 30, 2026','Expired','bad')]
    note=callout('bad','Certificates need attention','api.example.com expires in 9 days · shop.example.net has expired',btn('Renew all','secondary','refresh',True))
    return lst('Certificates','Certificates','GoNix and Let\'s Encrypt certificates, side by side',None,cols,rows,'Search domain',[select('All sources',160)],note=note)
def certs_wrap():
    p=certs();return p
def cert_detail():
    s=card('Details',[kv('Domain','app.example.com'),kv('Expires','Feb 17, 2027 14:02:11 UTC (62 days)'),kv('Issuer',"Let's Encrypt R11"),kv('Subject','CN=app.example.com'),kv('SANs','app.example.com, www.example.com'),kv('Key type','ECDSA P-256'),kv('SHA-256',mono('9F:2A:C4:77:1B:E0:…:5D:A1',MU)),kv('Key matches certificate',badge('Yes','ok',True)),kv('Chain',badge('Verified','ok',True)),kv('Path',mono('/etc/nginx/certs/app.example.com/'))],name='details')
    used=card('Used by',[F('r',[I('world',16,MU),T('app.example.com',14,600,TX,fw=True),I('chevron-right',16,MU2)],d='H',gap=10,cross='C',fw=True),F('r',[I('world',16,MU),T('www.example.com',14,400,TX,fw=True),I('chevron-right',16,MU2)],d='H',gap=10,cross='C',fw=True)],name='used',w=380)
    act=card('Actions',[btn('Renew (certbot + Cloudflare)','primary','refresh'),btn('Download chain','secondary','download'),btn('Delete certificate','dangerL','trash')],name='actions',w=380)
    return page('Certificates','app.example.com',"Let's Encrypt certificate",[badge('62 days left','ok',True)],[F('c',[s,F('side',[used,act],d='V',gap=16,w=380)],d='H',gap=16,fw=True)],back='Certificates',h=900)
def wildcard():
    return modal(certs(),'Get wildcard certificate',[callout('info','Automated with certbot','Issues *.domain.com using a Cloudflare DNS-01 challenge. Renews automatically.'),field('Domain','example.com',hint='Issues example.com and *.example.com'),field('Cloudflare API token','••••••••••••••••••••••••',icon='key',hint='Needs Zone:DNS:Edit. Stored in /etc/gonix, readable by root only.'),field('Email for expiry notices','admin@example.com',icon='mail')],[btn('Cancel','secondary'),btn('Issue certificate','primary','certificate')],w=560,y=120)
# ---- Access lists
def access():
    cols=[('Name',None),('Users',140),('Used by',220),('',90)]
    rows=[[nm('staging-users'),'3 users','2 hosts',rowacts('pencil','trash')],[nm('admins'),'2 users','1 host',rowacts('pencil','trash')],[nm('partners'),'5 users','Not used',rowacts('pencil','trash')]]
    return lst('Access Lists','Access Lists','HTTP Basic Auth, with bcrypt-hashed users','Create access list',cols,rows,'Search access lists')
def access_edit():
    cols=[('Username',None),('Password',200),('',60)]
    rows=[[T('alice',14,600,TX),T('••••••••  (bcrypt)',14,400,MU),rowacts('trash')],[T('bob',14,600,TX),T('••••••••  (bcrypt)',14,400,MU),rowacts('trash')],[T('carol',14,600,TX),T('••••••••  (bcrypt)',14,400,MU),rowacts('trash')]]
    return page('Access Lists','staging-users','Used by app.example.com, api.example.com',[btn('Delete list','dangerL','trash'),btn('Save','primary','check')],[card('Name',[field('List name','staging-users')],name='n'),F('b',[T('Users',16,600,TX,fw=True),btn('Add user','secondary','plus',True)],d='H',cross='C',fw=True),table(cols,rows,52)],back='Access Lists',h=900)
def access_adduser():
    return modal(access_edit(),'Add user',[field('Username','dave'),field('Password','••••••••••',icon='lock',hint='Stored as a bcrypt hash')],[btn('Cancel','secondary'),btn('Add user','primary','plus')],w=440,y=240)
# ---- IP lists
def iplists():
    cols=[('Name',None),('Mode',120),('Entries',260),('Used by',160),('',90)]
    rows=[[nm('office'),badge('Allow','ok'),mono('203.0.113.0/24, 198.51.100.8'),'3 hosts',rowacts('pencil','trash')],[nm('blocked-bots'),badge('Block','bad'),mono('192.0.2.0/24, 45.9.148.0/22 +14'),'all hosts',rowacts('pencil','trash')],[nm('db-clients'),badge('Allow','ok'),mono('10.0.0.0/8'),'1 stream',rowacts('pencil','trash')]]
    return lst('IP Lists','IP Access Lists','Allow or deny clients by IP address','Create IP list',cols,rows,'Search lists')
def iplist_edit():
    ents=[('203.0.113.0/24','Office network'),('198.51.100.8','Home VPN'),('192.0.2.44','CI runner')]
    rows=[F('e',[mono(a,TX,14,220),T(b,14,400,MU,fw=True),iconbtn('trash')],d='H',gap=12,pad=[0,16],h=48,cross='C',fw=True,stroke='#F0F1F4',sides='b') for a,b in ents]
    return page('IP Lists','office','Used by 3 hosts',[btn('Delete list','dangerL','trash'),btn('Save','primary','check')],[card('List',[F('r',[field('Name','office'),F('f',[T('Mode',13,600,'#374151'),seg(['Allow','Block'],'Allow')],d='V',gap=6)],d='H',gap=16,fw=True)],name='l'),card('Entries',[F('add',[field('','203.0.113.77 or 10.0.0.0/8',ph=True),btn('Add','secondary','plus')],d='H',gap=10,cross='MAX',fw=True),F('rows',rows,d='V',fw=True)],desc='IPs and CIDR ranges',name='e',gap=12)],back='IP Lists',h=900)
# ---- Real IP
def realip():
    opt=lambda t,d,on:F('opt/'+t,[radio(on),F('t',[T(t,14,600,TX),T(d,12,400,MU)],d='V',gap=1,fw=True)],d='H',gap=12,pad=14,fill='#F5F7FF' if on else WH,stroke=IND if on else BD,r=10,cross='C',fw=True)
    return page('Real Client IP','Real Client IP','Make logs, IP lists and rate limits see the visitor, not the proxy',[btn('Save','primary','check')],[callout('info','Currently trusting Cloudflare','Ranges updated 2 days ago · 22 networks'),card('Where does traffic come from?',[opt('Direct','Visitors connect to this server',False),opt('Cloudflare','Bundled ranges, or freshly downloaded',True),opt('Custom proxy / load balancer','Your own trusted proxies and header',False)],name='src',gap=10),card('Cloudflare',[F('r',[btn('Download fresh ranges','secondary','cloud-download'),T('Bundled ranges are used if you skip this',13,400,MU)],d='H',gap=12,cross='C',fw=True),field('Header','CF-Connecting-IP')],name='cf')],h=900)
# ---- Geo
def geo():
    cols=[('Name',None),('Mode',120),('Countries',300),('Used by',160),('',90)]
    rows=[[nm('eu-only'),badge('Allow','ok'),T('DE FR NL ES IT PL',14,400,'#374151'),'2 hosts',rowacts('pencil','trash')],[nm('sanctioned'),badge('Block','bad'),T('KP IR SY',14,400,'#374151'),'all hosts',rowacts('pencil','trash')]]
    note=callout('ok','GeoIP is set up','Database /usr/share/GeoIP/GeoLite2-Country.mmdb loaded by nginx',btn('Reconfigure','secondary',small=True))
    return lst('Country Blocking','Country Blocking','Allow or refuse clients by country','Create country list',cols,rows,'Search lists',note=note)
def geo_setup():
    return page('Country Blocking','Country Blocking','Allow or refuse clients by country',[],[callout('warn','GeoIP is not set up yet','Country blocking needs the geoip2 nginx module and a MaxMind database.'),card('Set up GeoIP',[field('MaxMind database path','/usr/share/GeoIP/GeoLite2-Country.mmdb',icon='database'),field('MaxMind license key (optional)','',ph=True,hint='Only needed to download the database for you'),F('b',[btn('Set up GeoIP','primary','bolt')],d='H',main='MAX',fw=True)],name='setup')],h=700)
# ---- Rate limits
def rates():
    cols=[('Name',None),('Requests',150),('Connections',150),('Burst',100),('Used by',140),('',90)]
    rows=[[nm('general'),mono('10 r/s'),mono('20 per IP'),'20','4 hosts',rowacts('pencil','trash')],[nm('api'),mono('30 r/s'),mono('50 per IP'),'60','2 hosts',rowacts('pencil','trash')],[nm('login'),mono('5 r/m'),mono('10 per IP'),'3','1 host',rowacts('pencil','trash')]]
    return lst('Rate Limits','Rate Limits','Limit requests and connections per client','Create rate limit',cols,rows,'Search rate limits')
def rate_edit():
    return page('Rate Limits','Create rate limit','Named limits can be attached to a host or a location',[],[card('Rate limit',[field('Name','login'),F('r',[field('Requests','5',w=140),F('f',[T('Per',13,600,'#374151'),seg(['second','minute'],'minute')],d='V',gap=6)],d='H',gap=12,cross='MAX',fw=True),F('r',[field('Burst','3',w=140),field('Concurrent connections per IP','10',w=280)],d='H',gap=12,fw=True),T('Start from a preset',13,600,'#374151'),F('p',[seg(['general','api','login'],'login')],d='H'),F('b',[btn('Cancel','secondary'),btn('Create','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='rl')],back='Rate Limits',h=800)
# ---- Upstreams
def upstreams():
    cols=[('Name',None),('Method',160),('Servers',120),('Health',160),('Used by',140),('',90)]
    rows=[[nm('api-pool'),'Round robin','3 servers',badge('3 healthy','ok',True),'api.example.com',rowacts('pencil','trash')],[nm('web-pool'),'Least connections','2 servers',badge('1 down','bad',True),'2 hosts',rowacts('pencil','trash')]]
    return lst('Upstream Groups','Upstream Groups','Load balancing across several backends','Create upstream group',cols,rows,'Search name or backend')
def upstream_edit():
    cols=[('Server',None),('Weight',90),('Role',110),('Max fails',100),('Timeout',100),('',60)]
    rows=[[mono('10.0.0.11:3000',TX,14),'3','Active','3','10s',rowacts('trash')],[mono('10.0.0.12:3000',TX,14),'1','Active','3','10s',rowacts('trash')],[mono('10.0.0.14:3000',TX,14),'1',badge('Backup','gray'),'3','10s',rowacts('trash')]]
    return page('Upstream Groups','api-pool','Used by api.example.com',[btn('Delete group','dangerL','trash'),btn('Save','primary','check')],[card('Group',[F('r',[field('Name','api-pool'),F('f',[T('Method',13,600,'#374151'),seg(['Round robin','Least connections','IP hash'],'Round robin')],d='V',gap=6)],d='H',gap=16,fw=True)],name='g'),F('b',[T('Servers',16,600,TX,fw=True),btn('Add server','secondary','plus',True)],d='H',cross='C',fw=True),table(cols,rows,52),callout('info','Passive health checks','A server that fails 3 times is skipped for 10 seconds.')],back='Upstream Groups',h=900)
# ---- Streams
def streams():
    cols=[('Name',None),('Listen',140),('Forward to',220),('Restricted to',160),('Enabled',80),('',90)]
    rows=[[nm('postgres'),mono('TCP 5432'),mono('10.0.0.5:5432'),badge('db-clients','ind'),toggle(True),rowacts('pencil','trash')],[nm('minecraft'),mono('TCP 25565'),mono('10.0.0.9:25565'),'Anyone',toggle(True),rowacts('pencil','trash')],[nm('dns'),mono('UDP 53'),mono('10.0.0.2:53'),'Anyone',toggle(False),rowacts('pencil','trash')]]
    return lst('Stream Proxies','Stream Proxies','Forward TCP/UDP ports: databases, SSH, DNS, game servers','Create stream proxy',cols,rows,'Search streams',note=callout('ok','Stream support is on','stream { } block in /etc/nginx/gonix-stream.conf'))
def stream_edit():
    return page('Stream Proxies','Create stream proxy','',[],[card('Stream proxy',[field('Name','postgres'),F('r',[F('f',[T('Protocol',13,600,'#374151'),seg(['TCP','UDP'],'TCP')],d='V',gap=6),field('Listen port','5432',w=160)],d='H',gap=16,cross='MAX',fw=True),field('Forward to','10.0.0.5:5432',hint='host:port or an upstream group'),field('Restrict to IP list','db-clients',select=True),F('b',[btn('Cancel','secondary'),btn('Create','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='st')],back='Stream Proxies',h=800)
# ---- Error pages
def errpages():
    cols=[('Name',None),('Codes',200),('Target',260),('Used by',140),('',90)]
    rows=[[nm('custom-502'),mono('502 503 504'),mono('/var/www/errors/down.html'),'3 hosts',rowacts('pencil','trash')],[nm('not-found'),mono('404'),mono('→ /404.html'),'1 host',rowacts('pencil','trash')]]
    return lst('Error Pages','Error Pages','Reusable snippets that map HTTP errors to your own HTML','Create snippet',cols,rows,'Search snippets')
def errpage_edit():
    return page('Error Pages','Create error pages snippet','',[],[card('Snippet',[field('Name','custom-502'),field('HTTP codes','502 503 504',hint='Space-separated'),F('f',[T('Page',13,600,'#374151'),seg(['HTML file','Redirect'],'HTML file')],d='V',gap=6),field('HTML file','/var/www/errors/down.html',icon='file-text'),F('b',[btn('Cancel','secondary'),btn('Create','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='ep')],back='Error Pages',h=800)
