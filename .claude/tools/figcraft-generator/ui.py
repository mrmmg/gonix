from lib import *
IND='#4F46E5';INDD='#4338CA';INDL='#EEF2FF'
TX='#111827';MU='#6B7280';MU2='#9CA3AF';BD='#E5E7EB';BG='#F7F8FA';WH='#FFFFFF'
KIND={'ok':('#DCFCE7','#166534'),'warn':('#FEF3C7','#92400E'),'bad':('#FEE2E2','#991B1B'),'info':('#DBEAFE','#1E40AF'),'gray':('#F3F4F6','#4B5563'),'ind':(INDL,INDD)}
def badge(t,k='gray',dot=False):
    bg,fg=KIND[k]
    ch=[]
    if dot:ch.append(R(6,6,fg,3,name='dot'))
    ch.append(T(t,12,600,fg))
    return F('Badge/'+t,ch,d='H',gap=6,pad=[3,10],fill=bg,r=999,cross='C')
def btn(label,kind='primary',icon=None,small=False):
    h=32 if small else 40
    st={'primary':(IND,None,WH),'secondary':(WH,BD,'#374151'),'danger':('#DC2626',None,WH),'dangerL':(WH,'#FCA5A5','#B91C1C'),'ghost':(None,None,'#374151')}[kind]
    ch=[]
    if icon:ch.append(I(icon,16,st[2]))
    ch.append(T(label,13 if small else 14,600,st[2]))
    return F('Button/'+label,ch,d='H',gap=8,pad=[0,12 if small else 16],h=h,fill=st[0],stroke=st[1],r=8,cross='C',main='C')
def iconbtn(icon,c=MU,box=32,fill=None,stroke=None):
    return F('IconButton/'+icon,[I(icon,18,c)],d='H',w=box,h=box,main='C',cross='C',r=8,fill=fill,stroke=stroke)
def toggle(on=True):
    return F('Toggle '+('on' if on else 'off'),[R(16,16,WH,8,name='knob')],d='H',w=36,h=20,pad=2,fill=IND if on else '#D1D5DB',r=10,main='MAX' if on else 'MIN',cross='C')
def check(on=True):
    return F('Checkbox',[I('check',12,WH)] if on else [],d='H',w=18,h=18,r=5,fill=IND if on else WH,stroke=None if on else '#D1D5DB',main='C',cross='C')
def radio(on=True):
    return F('Radio',[R(8,8,IND,4)] if on else [],d='H',w=18,h=18,r=9,fill=WH,stroke=IND if on else '#D1D5DB',sw=2 if on else 1,main='C',cross='C')
def field(label,val='',ph=False,hint=None,w=None,icon=None,select=False,suffix=None,err=None,area=False,fw=True):
    inner=[]
    if icon:inner.append(I(icon,16,MU2))
    inner.append(T(val,14,400,MU2 if ph else TX,fw=True))
    if suffix:inner.append(T(suffix,13,400,MU))
    if select:inner.append(I('chevron-down',16,MU2))
    box=F('Input',inner,d='H',gap=8,pad=[0,12] if not area else [10,12],h=40 if not area else 96,fill=WH,stroke='#DC2626' if err else '#D1D5DB',r=8,cross='C' if not area else 'MIN',fw=True)
    ch=[]
    if label:ch.append(T(label,13,600,'#374151'))
    ch.append(box)
    if err:ch.append(T(err,12,400,'#DC2626'))
    elif hint:ch.append(T(hint,12,400,MU,fw=True))
    return F('Field/'+(label or val),ch,d='V',gap=6,w=w,fw=(w is None and fw))
def srow(label,desc,ctrl,last=False):
    return F('Setting/'+label,[F('txt',[T(label,14,600,TX),T(desc,13,400,MU,fw=True)] if desc else [T(label,14,600,TX)],d='V',gap=2,fw=True),ctrl],d='H',gap=24,pad=[16,0],cross='C',fw=True,stroke=None if last else '#F0F1F4',sides='b')
def card(title,ch,desc=None,action=None,pad=24,fw=True,w=None,gap=16,name=None):
    head=None
    if title:
        left=F('t',[T(title,16,600,TX)]+([T(desc,13,400,MU,fw=True)] if desc else []),d='V',gap=2,fw=True)
        head=F('Head',[left]+([action] if action else []),d='H',gap=16,cross='C',fw=True,pad=[18,24,14,24] if pad==0 else 0,stroke=BD if pad==0 else None,sides='b')
    return F('Card/'+(name or title or 'card'),([head] if head else [])+ch,d='V',gap=gap,pad=pad,fill=WH,stroke=BD,r=12,fw=fw,w=w,shadow='s')
def callout(kind,title,text,action=None):
    c={'ok':('#F0FDF4','#86EFAC','#166534','circle-check'),'warn':('#FFFBEB','#FCD34D','#92400E','alert-triangle'),'bad':('#FEF2F2','#FCA5A5','#991B1B','alert-triangle'),'info':('#EFF6FF','#93C5FD','#1E40AF','info-circle')}[kind]
    body=F('t',[T(title,14,600,c[2])]+([T(text,13,400,c[2],fw=True)] if text else []),d='V',gap=2,fw=True)
    return F('Callout/'+kind,[I(c[3],20,c[2]),body]+([action] if action else []),d='H',gap=12,pad=[14,16],fill=c[0],stroke=c[1],r=10,fw=True,cross='MIN' if text else 'C')
def tabs(items,active):
    ch=[]
    for t in items:
        on=t==active
        ch.append(F('Tab/'+t,[T(t,14,600 if on else 400,IND if on else MU)],d='H',pad=[10,2,12,2],stroke=IND if on else None,sw=2,sides='b',cross='C'))
    return F('Tabs',ch,d='H',gap=24,fw=True,stroke=BD,sides='b')
def seg(items,active):
    ch=[F('Seg/'+t,[T(t,13,600,TX if t==active else MU)],d='H',pad=[6,14],fill=WH if t==active else None,r=6,shadow='s' if t==active else False) for t in items]
    return F('Segmented',ch,d='H',gap=2,pad=3,fill='#EEF0F3',r=9)
def search(ph='Search…',w=320):
    return F('Search',[I('search',16,MU2),T(ph,14,400,MU2)],d='H',gap=8,pad=[0,12],h=40,w=w,fill=WH,stroke='#D1D5DB',r=8,cross='C')
def select(val,w=None):
    return F('Select',[T(val,14,400,'#374151',fw=True if w else False),I('chevron-down',16,MU2)],d='H',gap=8,pad=[0,12],h=40,w=w,fill=WH,stroke='#D1D5DB',r=8,cross='C')
def th(cols):
    return F('Head',[T(t.upper(),11,600,MU,w=w,fw=(w is None)) for t,w in cols],d='H',gap=16,pad=[0,24],h=40,fill='#FAFAFB',cross='C',fw=True,stroke=BD,sides='b')
def cell(node,w):
    return F('cell',[node],d='H',w=w,cross='C') if w else F('cell',[node],d='H',fw=True,cross='C')
def row(cells,cols,h=60,last=False,hl=False):
    ch=[cell(c if not isinstance(c,str) else T(c,14,400,'#374151',fw=True),w) for c,(t,w) in zip(cells,cols)]
    return F('Row',ch,d='H',gap=16,pad=[0,24],h=h,cross='C',fw=True,fill='#F5F7FF' if hl else None,stroke=None if last else '#F0F1F4',sides='b')
def table(cols,rows,h=60):
    rs=[row(r,cols,h,last=(i==len(rows)-1)) for i,r in enumerate(rows)]
    return F('Table',[th(cols)]+rs,d='V',fill=WH,stroke=BD,r=12,clip=True,fw=True,shadow='s')
def nm(t,sub=None):
    return F('name',[T(t,14,600,TX)]+([T(sub,12,400,MU)] if sub else []),d='V',gap=1)
def mono(t,c='#374151',size=13,w=None,fw=False):return T(t,size,400,c,w=w,fw=fw,mono=True)
def dot(c):return R(8,8,c,4,name='dot')
def status(t,k):return badge(t,k,dot=True)
NAV=[('Overview',[('layout-dashboard','Dashboard')]),
('Sites',[('world','Hosts'),('certificate','Certificates')]),
('Access',[('key','Access Lists'),('shield-lock','IP Lists'),('flag','Country Blocking'),('map-pin','Real Client IP')]),
('Traffic',[('gauge','Rate Limits'),('topology-star-3','Upstream Groups'),('plug-connected','Stream Proxies'),('file-alert','Error Pages')]),
('Operations',[('file-text','Logs'),('checklist','Config Check'),('history','History'),('heart-rate-monitor','Monitoring'),('server','Nginx Status')]),
('System',[('transfer','Export & Import'),('cloud-download','Updates'),('settings','Settings'),('flask','Lab')])]
def sidebar(active,h=1024):
    groups=[F('Brand',[F('logo',[T('G',16,700,WH)],d='H',w=30,h=30,fill=IND,r=8,main='C',cross='C'),T('GoNix',19,700,TX)],d='H',gap=10,pad=[4,10,12,10],cross='C')]
    for g,items in NAV:
        ch=[T(g.upper(),11,600,MU2,name='group/'+g)]
        for ic,t in items:
            on=t==active
            extra=[]
            if t=='Certificates':extra=[F('b',[T('1',11,700,'#991B1B')],d='H',w=20,h=20,fill='#FEE2E2',r=10,main='C',cross='C')]
            if t=='Updates':extra=[R(8,8,IND,4,name='dot')]
            ch.append(F('Nav/'+t,[I(ic,18,INDD if on else MU),T(t,14,600 if on else 400,INDD if on else '#4B5563',fw=True)]+extra,d='H',gap=10,pad=[0,10],h=34,fill=INDL if on else None,r=8,cross='C',fw=True))
        ch[0]=F('lbl',[ch[0]],d='H',pad=[0,10,4,10]);groups.append(F('group',ch,d='V',gap=1,fw=True))
    inner=F('nav',groups,d='V',gap=14,fw=True,fh=True)
    foot=F('Instance',[I('server',16,MU),F('i',[T('Instance',11,400,MU),T('default',13,600,TX)],d='V'),I('chevron-down',16,MU2)],d='H',gap=10,pad=[8,10],fill='#F9FAFB',stroke=BD,r=8,cross='C',fw=True)
    return F('Sidebar',[inner,foot],d='V',gap=12,pad=[20,14,16,14],w=248,fh=True,fill=WH,stroke=BD,sides='r')
def page(active,title,sub,actions,content,h=1024,back=None,gap=24,tabsrow=None):
    left=[]
    if back:left.append(F('Back',[I('arrow-left',14,MU),T(back,13,400,MU)],d='H',gap=6,cross='C'))
    left.append(T(title,26,700,TX))
    if sub:left.append(T(sub,14,400,MU))
    head=F('Header',[F('titles',left,d='V',gap=4,fw=True)]+([F('actions',actions,d='H',gap=10,cross='C')] if actions else []),d='H',gap=16,cross='MAX' if not back else 'MAX',fw=True)
    main=F('Main',[head]+([tabsrow] if tabsrow else [])+content,d='V',gap=gap,pad=[36,40,40,40],fw=True,fh=True)
    return F('Page/'+title,[sidebar(active,h),main],d='H',w=1440,h=h,fill=BG,clip=True)
def modal(base,title,body,foot,w=560,sub=None,y=None):
    hd=F('mh',[F('t',[T(title,18,700,TX)]+([T(sub,13,400,MU,fw=True)] if sub else []),d='V',gap=2,fw=True),iconbtn('x')],d='H',gap=12,cross='MIN',fw=True)
    m=F('Modal/'+title,[hd]+body+[F('foot',foot,d='H',gap=10,main='MAX',cross='C',fw=True)],d='V',gap=20,pad=24,w=w,fill=WH,r=16,shadow='big')
    H=base.h
    mh=y if y is not None else 80
    return F('Dialog/'+title,[base,R(1440,H,'#0F172A99',name='scrim',x=0,y=0),(setattr(m,'x',(1440-w)//2) or setattr(m,'y',mh) or m)],d=None,w=1440,h=H,fill=BG)

def kv(k,v,w=150):
    return F('kv/'+k,[T(k,13,400,MU,w=w),(T(v,13,500,TX,fw=True) if isinstance(v,str) else (setattr(v,'fw',True) if getattr(v,'t','')=='T' else None) or v)],d='H',gap=12,cross='C',fw=True)
def stat(label,val,sub=None,c=TX,icon=None):
    return F('Stat/'+label,[F('t',[T(label,13,400,MU),T(val,26,700,c)]+([T(sub,12,400,MU)] if sub else []),d='V',gap=3,fw=True)]+([F('ic',[I(icon,20,IND)],d='H',w=40,h=40,fill=INDL,r=10,main='C',cross='C')] if icon else []),d='H',gap=12,pad=20,fill=WH,stroke=BD,r=12,fw=True,shadow='s',cross='MIN')
def rowacts(*ic):
    return F('acts',[iconbtn(i) for i in ic],d='H',gap=2)
def lst(active,title,sub,create,cols,rows,searchph,extra=None,h=1024,note=None,h_row=60):
    bar=F('bar',[search(searchph,340)]+(extra or []),d='H',gap=12,fw=True)
    c=[bar]
    if note:c.insert(0,note)
    c.append(table(cols,rows,h_row))
    return page(active,title,sub,[btn(create,'primary','plus')] if create else [],c,h)
def actionbar(label_apply='Apply changes'):
    return F('bar',[T('Nothing is written until you apply. Every change is tested with nginx -t and rolled back if the test fails.',13,400,MU,fw=True),btn('Cancel','secondary'),btn(label_apply,'primary','check')],d='H',gap=12,cross='C',fw=True)
