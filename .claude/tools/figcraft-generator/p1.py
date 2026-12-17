from ui import *
# ---------- 1 Dashboard
def dashboard():
    alerts=[callout('bad','Certificates need attention','api.example.com expires in 9 days · shop.example.net has expired',btn('View certificates','secondary',small=True)),
            callout('warn','Some hosts are not loaded by nginx','legacy.example.com: file name has no recognised extension (nginx.conf only loads *.conf)',btn('See details','secondary',small=True)),
            callout('info','GoNix 2.5.0 is available (you have 2.4.0)','Update from a terminal:  sudo gonix update',btn('Release notes','secondary',small=True))]
    stats=F('stats',[stat('Hosts','12','10 enabled · 2 disabled',icon='world'),stat('Certificates','8','1 expiring · 1 expired',icon='certificate'),stat('Requests / 24h','48,210','37 server errors (5xx)',icon='activity'),stat('Nginx','Running','1.26.2 · up 12d 4h',c='#166534',icon='server')],d='H',gap=16,fw=True)
    svc=card('Nginx service',[kv('Master PID','1042'),kv('Workers','4 · 38 MB'),kv('Listening','80, 443, 8443'),kv('Config test',badge('nginx -t passed','ok',True)),F('b',[btn('Reload','secondary','rotate-clockwise',True),btn('Restart','secondary','refresh',True),btn('Stop','dangerL','player-stop',True)],d='H',gap=8)],name='svc',w=420)
    ch=[('2 min ago','Host app.example.com: enabled HSTS preset','ok'),('1 h ago','Certificate renewed: static.example.com','ok'),('Yesterday','Upstream group api-pool: added server 10.0.0.14','ok'),('Yesterday','Reload failed, previous config restored','bad')]
    rec=[F('r',[dot('#16A34A' if k=='ok' else '#DC2626'),F('t',[T(a,14,400,TX),T(w,12,400,MU)],d='V',gap=1,fw=True)],d='H',gap=12,cross='C',fw=True) for w,a,k in ch]
    hist=card('Recent changes',rec,action=btn('All history','ghost',small=True),name='recent',gap=14)
    hist.fw=True
    quick=card('Quick actions',[F('q',[btn('Add host','primary','plus'),btn('Get wildcard certificate','secondary','certificate'),btn('Run config check','secondary','checklist'),btn('Open live logs','secondary','file-text')],d='H',gap=10)],name='quick')
    return page('Dashboard','Dashboard','Everything GoNix manages on this server at a glance',[],alerts+[stats,F('two',[hist,svc],d='H',gap=16,fw=True),quick],gap=16)
# ---------- 2 Hosts list
def hosts():
    cols=[('Domain',280),('Target',None),('Type',100),('SSL',130),('Enabled',70),('',44)]
    r=lambda d,sub,t,ty,ssl,on,un=False:[F('n',[T(d,14,600,TX)]+([T(sub,12,400,MU)] if sub else [])+([badge('unmanaged','warn')] if un else []),d='V',gap=2),mono(t),ty,ssl,toggle(on) if not un else T('—',14,400,MU2),iconbtn('dots-vertical')]
    rows=[r('app.example.com','+ www.example.com','http://127.0.0.1:3000','Proxy',badge('Valid · 62d','ok'),True),
          r('api.example.com','','upstream api-pool','Proxy',badge('Expires · 9d','bad'),True),
          r('static.example.com','','/var/www/static','Static',badge('Valid · 74d','ok'),True),
          r('old.example.com','','→ https://new.example.com (301)','Redirect',badge('No SSL','gray'),False),
          r('shop.example.net','','http://127.0.0.1:8081','Proxy',badge('Expired','bad'),True),
          r('legacy.example.com','hand-written file','/var/www/legacy','Static',badge('No SSL','gray'),True,True)]
    return lst('Hosts','Hosts','12 hosts · 10 enabled','Add host',cols,rows,'Search domain, alias or backend',[select('All types',150),select('All states',150)],h_row=64)
# ---------- 3 Add host wizard
def stepper(n):
    steps=['Domain & type','Upstream','SSL','Options','Review']
    ch=[]
    for i,s in enumerate(steps,1):
        on=i==n;done=i<n
        c=F('c',[I('check',14,WH)] if done else [T(str(i),12,700,WH if on else MU)],d='H',w=26,h=26,r=13,fill=IND if (on or done) else '#E5E7EB',main='C',cross='C')
        ch.append(F('step',[c,T(s,13,600 if on else 400,TX if on else MU)],d='H',gap=8,cross='C'))
        if i<len(steps):ch.append(R(36,1,'#D1D5DB',name='line'))
    return F('Stepper',ch,d='H',gap=12,cross='C')
def wiz(n,title,sub,body,nxt='Next',back=True):
    foot=F('foot',[btn('Back','secondary','arrow-left') if back else btn('Cancel','ghost'),btn(nxt,'primary','arrow-right' if nxt=='Next' else 'check')],d='H',main='SB',cross='C',fw=True)
    card_=F('Wizard card',[T(title,20,700,TX),T(sub,14,400,MU,fw=True)]+body+[foot],d='V',gap=20,pad=32,w=720,fill=WH,stroke=BD,r=16,shadow='s')
    holder=F('center',[card_],d='H',main='C',fw=True)
    return page('Hosts','Add host','Step %d of 5'%n,[btn('Cancel','ghost')],[stepper(n),holder],gap=28)
def w1():
    modes=[('Reverse proxy','Pass visitors on to an app','topology-star-3',True),('Static site','Serve files from a folder','file-text',False),('Redirect','Send a whole domain elsewhere','arrow-right',False)]
    mc=[F('Mode/'+t,[F('i',[I(ic,22,IND if on else MU)],d='H',w=44,h=44,r=10,fill=INDL if on else '#F3F4F6',main='C',cross='C'),T(t,14,600,TX),T(d,12,400,MU,fw=True)],d='V',gap=8,pad=16,fill='#F5F7FF' if on else WH,stroke=IND if on else BD,sw=2 if on else 1,r=12,fw=True) for t,d,ic,on in modes]
    return wiz(1,'Domain and type','Which domain are you setting up and what should it do?',[field('Domain name','shop.example.com',hint='Hosts are named after their domain: sites-available/shop.example.com'),field('Additional domain names (optional)','www.shop.example.com',hint='Space-separated aliases served by the same host'),F('modes',mc,d='H',gap=12,fw=True),field('File name extension','none',select=True,hint='nginx.conf loads several kinds from sites-enabled')],back=False)
def w2():
    return wiz(2,'Upstream','Where should visitors be passed on to?',[F('r',[field('Upstream host / IP','127.0.0.1'),field('Port','8080',w=140)],d='H',gap=12,fw=True),F('r2',[F('f',[T('Protocol',13,600,'#374151'),seg(['http','https'],'http')],d='V',gap=6,fw=True),F('f',[T('HTTP version to upstream',13,600,'#374151'),seg(['1.0','1.1'],'1.1')],d='V',gap=6,fw=True)],d='H',gap=12,fw=True),
        card(None,[srow('WebSocket support','Sets Upgrade, Connection and proxy_http_version',toggle(True)),srow('Forwarded headers','Host, X-Real-IP, X-Forwarded-For, X-Forwarded-Proto',toggle(True),True)],pad=[4,16],gap=0,name='opts'),
        F('t',[field('Connect timeout','60s'),field('Read timeout','60s'),field('Send timeout','60s')],d='H',gap=12,fw=True)])
def w3():
    certs=[('shop.example.com','Let\'s Encrypt','62d left','ok',True),('*.example.com','GoNix','41d left','ok',False),('Issue a new certificate later','','',None,False)]
    cc=[F('Cert/'+n,[radio(on),F('t',[T(n,14,600,TX),T(s,12,400,MU)] if s else [T(n,14,600,TX)],d='V',gap=1,fw=True)]+([badge(e,k)] if k else []),d='H',gap=12,pad=14,fill='#F5F7FF' if on else WH,stroke=IND if on else BD,r=10,cross='C',fw=True) for n,s,e,k,on in certs]
    return wiz(3,'SSL','Serve this host over HTTPS.',[card(None,[srow('Enable SSL for this host','',toggle(True),True)],pad=[4,16],gap=0),T('Certificate',13,600,'#374151'),F('certs',cc,d='V',gap=8,fw=True),card(None,[srow('HTTP/2','',toggle(True)),srow('HTTP/3 (QUIC)','Your nginx build supports it',toggle(False)),srow('Redirect HTTP to HTTPS','',toggle(True),True)],pad=[4,16],gap=0)])
def w4():
    return wiz(4,'Options','Optional extras. You can change all of these later.',[field('Error pages snippet','none',select=True,hint='Reusable pages for 502, 503, 504 …'),T('Presets',13,600,'#374151'),F('pr',[F('p',[check(on),T(t,14,400,TX)],d='H',gap=10,cross='C') for t,on in [('Security headers',True),('HSTS',True),('Gzip compression',False),('Static asset caching',False),('Block sensitive files',True),('Block bad bots',False)]],d='V',gap=10,pad=16,fill='#FAFAFB',stroke=BD,r=10,fw=True)])
def w5():
    lines=['Visitors are passed on to the app at 127.0.0.1:8080','WebSocket connections are supported','Served over HTTPS with the Let\'s Encrypt certificate for shop.example.com (62d left)','HTTP is redirected to HTTPS','Security headers and HSTS are added']
    return wiz(5,'Review','This is what is about to change, in plain words.',[F('lines',[F('l',[I('circle-check',18,'#16A34A'),T(l,14,400,TX,fw=True)],d='H',gap=10,cross='C',fw=True) for l in lines],d='V',gap=12,pad=18,fill='#FAFAFB',stroke=BD,r=10,fw=True),callout('info','Safe by design','The result is tested with nginx -t and put back automatically if the test fails.')],nxt='Apply')
