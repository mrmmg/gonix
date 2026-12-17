from ui import *
from p1 import *
from p2 import *
from p3 import *
# ---- Logs
def logs():
    ls=[('12:04:11','502','GET','app.example.com','/api/orders','203.0.113.8','#DC2626'),('12:04:02','200','GET','static.example.com','/img/logo.png','198.51.100.4','#16A34A'),('12:03:52','500','POST','app.example.com','/api/checkout','198.51.100.23','#DC2626'),('12:03:40','301','GET','old.example.com','/','192.0.2.77','#2563EB'),('12:03:31','200','GET','app.example.com','/static/app.js','192.0.2.9','#16A34A'),('12:03:12','404','GET','api.example.com','/v1/missing','203.0.113.50','#D97706'),('12:02:58','200','GET','app.example.com','/','198.51.100.4','#16A34A')]
    rows=[F('log',[mono(a,MU,13,76),T(b,13,600,c,w=40),mono(m,'#374151',13,46),mono(h,TX,13,170),mono(p,'#374151',13,fw=True),mono(ip,MU,13,120),iconbtn('ban','#B91C1C',28)],d='H',gap=14,pad=[0,20],h=44,cross='C',fw=True,stroke='#F0F1F4',sides='b') for a,b,m,h,p,ip,c in ls]
    st=[stat('Requests','48,210'),stat('Errors (5xx)','37',c='#DC2626'),stat('Unique IPs','1,904')]
    top=card('Top paths',[F('r',[mono(p,TX,13,fw=True),T(n,13,600,MU)],d='H',fw=True) for p,n in [('/api/orders','8,120'),('/','6,044'),('/static/app.js','5,310')]],name='top',gap=10)
    topip=card('Top IPs',[F('r',[mono(p,TX,13,fw=True),T(n,13,600,MU)],d='H',fw=True) for p,n in [('198.51.100.4','2,410'),('203.0.113.8','1,877'),('192.0.2.9','902')]],name='topip',gap=10)
    return page('Logs','Logs','Access and error logs · live',[btn('Pause','secondary','player-stop'),btn('Summary','secondary','list-details')],[F('bar',[select('All hosts',200),seg(['Access','Error'],'Access'),F('f',[I('filter',16,IND),T('status:5xx',14,400,IND),I('x',14,MU2)],d='H',gap=8,pad=[0,12],h=40,fill=INDL,stroke='#C7D2FE',r=8,cross='C',fw=True)],d='H',gap=12,cross='C',fw=True),F('stats',st,d='H',gap=16,fw=True),F('log',rows,d='V',fill=WH,stroke=BD,r=12,clip=True,fw=True,shadow='s'),F('two',[top,topip],d='H',gap=16,fw=True)],gap=16,h=1024)
# ---- Config check
def check_():
    items=[('bad','Certificate expired','shop.example.net uses an expired certificate','Renew certificate'),('bad','Upstream unreachable','web-pool: 10.0.0.22:3000 refused the connection','Open upstream'),('warn','Duplicate server_name','shop.example.com is defined in 2 files','View hosts'),('warn','Host not loaded by nginx','legacy.example.com: file name has no recognised extension','Fix name'),('info','Unused snippet','Error pages snippet "not-found" is not used by any host','Delete'),('ok','Backends reachable','api-pool: 3 of 3 servers respond','')]
    cc={'bad':('#FEE2E2','#B91C1C','circle-x'),'warn':('#FEF3C7','#B45309','alert-triangle'),'info':('#DBEAFE','#1D4ED8','info-circle'),'ok':('#DCFCE7','#15803D','circle-check')}
    rows=[F('Finding',[F('i',[I(cc[k][2],18,cc[k][1])],d='H',w=36,h=36,r=18,fill=cc[k][0],main='C',cross='C'),F('t',[T(t,14,600,TX),T(d,13,400,MU)],d='V',gap=1,fw=True)]+([btn(a,'secondary',small=True)] if a else []),d='H',gap=14,pad=[14,20],cross='C',fw=True,stroke='#F0F1F4',sides='b') for k,t,d,a in items]
    return page('Config Check','Config Check','Conflicts, missing files, expiring certificates and dead upstreams',[btn('Run again','primary','refresh')],[F('stats',[stat('Errors','2',c='#DC2626'),stat('Warnings','2',c='#D97706'),stat('Notes','1'),stat('Passed','14',c='#16A34A')],d='H',gap=16,fw=True),F('list',rows,d='V',fill=WH,stroke=BD,r=12,clip=True,fw=True,shadow='s')],gap=20)
# ---- History
def history():
    cols=[('When',200),('Commit',110),('Change',None),('User',110),('',200)]
    r=lambda w,h,m,u:[T(w,14,400,TX),mono(h,MU),T(m,14,400,'#374151',fw=True),T(u,14,400,MU),F('a',[btn('View diff','ghost',small=True),btn('Restore','secondary',small=True)],d='H',gap=6)]
    rows=[r('2026-12-17 12:01','3f9a2c1e','host app.example.com: enable preset hsts','mmg'),r('2026-12-17 09:14','b81d7e04','certificate static.example.com renewed','root'),r('2026-12-16 18:40','a02c55d9','upstream api-pool: add 10.0.0.14:3000 (backup)','mmg'),r('2026-12-16 11:03','7e44c0b2','host shop.example.net created','mmg'),r('2026-12-15 16:22','19d0a8f6','rate limit login created','mmg')]
    return lst('History','Configuration History','Every change is a Git commit, kept outside /etc/nginx',None,cols,rows,'Search changes')
def history_diff():
    d=[('  server {','n'),('      listen 443 ssl;','n'),('-     add_header X-Frame-Options "SAMEORIGIN";','d'),('+     add_header X-Frame-Options "DENY" always;','a'),('+     add_header Strict-Transport-Security "max-age=31536000" always;','a'),('      location / {','n'),('          proxy_pass http://127.0.0.1:3000;','n'),('      }','n')]
    bg={'n':None,'d':'#FEE2E2','a':'#DCFCE7'};fg={'n':'#374151','d':'#991B1B','a':'#166534'}
    code=F('diff',[F('l',[mono(t,fg[k],13,fw=True)],d='H',pad=[4,16],fill=bg[k],fw=True) for t,k in d],d='V',pad=[10,0],fill=WH,stroke=BD,r=10,clip=True,fw=True)
    return page('History','3f9a2c1e','host app.example.com: enable preset hsts · mmg · 2026-12-17 12:01',[btn('Restore this state','primary','arrow-back-up')],[code,callout('info','Restoring is safe','The state is written, tested with nginx -t and rolled back if the test fails. Restoring is recorded as a new commit.')],back='History',h=800)
# ---- Monitoring
def monitoring():
    st=card('Exporter',[F('r',[status('Running','ok'),T('systemd unit gonix-exporter · listening on 127.0.0.1:9113',13,400,MU,fw=True)],d='H',gap=12,cross='C',fw=True),F('b',[btn('Restart','secondary','refresh'),btn('Stop','dangerL','player-stop'),btn('Disable','secondary','power')],d='H',gap=10)],name='exp')
    sets=card('Settings',[field('Listen address','127.0.0.1:9113'),field('Host filter','*.example.com',hint='Only export these hosts'),T('Collectors',13,600,'#374151'),F('c',[F('x',[check(True),T(t,14,400,TX)],d='H',gap=10,cross='C') for t in ['Certificates','Backends','Hosts','Nginx','Traffic']],d='H',gap=22),srow('nginx stub_status','Needed for nginx connection metrics',toggle(True),True),F('b',[btn('Save settings','primary','check')],d='H',main='MAX',fw=True)],name='set')
    tools=card('Tools',[btn('Preview metrics','secondary','eye'),btn('Save Grafana dashboard','secondary','download'),btn('View systemd unit','secondary','terminal-2')],name='tools',w=360)
    return page('Monitoring','Monitoring','Prometheus exporter for Grafana',[],[st,F('c',[sets,tools],d='H',gap=16,fw=True)],h=900)
# ---- Nginx status
def status_():
    svc=card('Service',[F('r',[status('Running','ok'),T('active since Dec 5, 08:12',13,400,MU,fw=True)],d='H',gap=12,cross='C',fw=True),F('b',[btn('Start','secondary','player-play'),btn('Stop','dangerL','player-stop'),btn('Restart','secondary','refresh'),btn('Reload','secondary','rotate-clockwise'),btn('Test configuration','primary','check')],d='H',gap=10)],name='svc')
    proc=card('Processes',[kv('Master','PID 1042 · 12 MB'),kv('Worker','PID 1051 · 9 MB'),kv('Worker','PID 1052 · 10 MB'),kv('Worker','PID 1053 · 9 MB'),kv('Worker','PID 1054 · 10 MB')],name='proc')
    ports=card('Listening ports',[F('r',[mono(p,TX,14,100),T(d,13,400,MU,fw=True)],d='H',fw=True) for p,d in [('0.0.0.0:80','HTTP'),('0.0.0.0:443','HTTPS'),('0.0.0.0:8443','HTTPS (alt)')]]+[kv('Version','nginx 1.26.2'),kv('Uptime','12d 4h')],name='ports',gap=10)
    return page('Nginx Status','Nginx Status','Service control and process monitoring',[],[svc,F('c',[proc,ports],d='H',gap=16,fw=True),callout('ok','nginx -t passed','Last test 12:04:30 · configuration is valid')],h=900)
# ---- Export & import
def transfer():
    ex=card('Export',[T('Move everything GoNix manages to another server in one archive.',14,400,MU,fw=True),F('c',[F('x',[check(True),T(t,14,400,TX)],d='H',gap=10,cross='C') for t in ['Hosts and snippets','Certificates (includes private keys)','Access lists and IP lists','Settings']],d='V',gap=10),btn('Export archive','primary','file-export')],name='ex')
    im=card('Import',[T('Restore from a GoNix archive.',14,400,MU,fw=True),F('drop',[I('upload',24,MU2),T('Choose an archive',14,600,'#374151'),T('.tar.gz',12,400,MU)],d='V',gap=6,pad=28,cross='C',fill='#FAFAFB',stroke='#D1D5DB',r=10,fw=True),btn('Import','secondary','file-import')],name='im')
    npm=card('Nginx Proxy Manager',[T('Bring proxy hosts, redirects, streams, certificates and access lists from an existing NPM.',14,400,MU,fw=True),field('NPM data directory','/opt/npm/data',icon='database'),btn('Preview import','secondary','eye')],name='npm')
    return page('Export & Import','Export & Import','Migrate to or from another server',[],[F('c',[ex,im],d='H',gap=16,fw=True),npm],h=900)
# ---- Updates
def updates():
    return page('Updates','Updates','Keep GoNix up to date',[btn('Check now','secondary','refresh')],[callout('info','GoNix 2.5.0 is available','You have 2.4.0 · released 3 days ago',btn('Release notes','secondary','external-link',True)),card('How to update',[T('Updates are installed from a terminal. The download is SHA-256 verified and the previous version is kept.',14,400,MU,fw=True),F('code',[mono('sudo gonix update',  '#E5E7EB',14)],d='H',pad=[12,16],fill='#111827',r=8,fw=True),F('code2',[mono('sudo gonix update --rollback','#E5E7EB',14)],d='H',pad=[12,16],fill='#111827',r=8,fw=True)],name='how')],h=700)
# ---- Settings
def settings():
    return page('Settings','Settings','GoNix configuration and update options',[btn('Save','primary','check')],[card('Updates',[srow('Check for updates','Ask GitHub once a day for a new GoNix release',toggle(True)),srow('Restart the monitoring exporter after an update','So it runs the new version',toggle(True),True)],pad=[8,24],gap=0,name='upd'),card('Paths',[field('Nginx config directory','/etc/nginx',icon='server'),field('Certificates directory','/etc/nginx/certs'),field("Let's Encrypt directory",'/etc/letsencrypt'),field('Audit log file','/var/log/gonix/audit.log')],name='paths'),card('Nginx instance',[F('r',[T('Manage several Nginx installations from one GoNix.',14,400,MU,fw=True),select('default',200)],d='H',gap=12,cross='C',fw=True)],name='inst')],h=1000)
# ---- Lab
def lab():
    return page('Lab','Lab','A separate Nginx with hand-written test hosts, for trying GoNix',[btn('Enter lab','primary','flask')],[callout('warn','Changes in the lab never touch the real server','Lab nginx runs in a separate directory with its own sites-enabled.'),card('Lab status',[kv('State',badge('Ready','ok',True)),kv('Config directory',mono('/var/lib/gonix/lab/nginx')),kv('Hand-written hosts','4 sample files'),kv('Include style',select('include sites-enabled/*.conf',320)),F('b',[btn('Reset lab','dangerL','refresh'),btn('Stop lab','secondary','player-stop')],d='H',gap=10)],name='lab')],h=700)
# ---- Dashboard variants
def dash_with_alerts():return dashboard()
