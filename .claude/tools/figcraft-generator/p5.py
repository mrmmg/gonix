# Phase 7 screens: the panel's own auth screens, the system screens as built,
# and the empty / loading / error states.
from p4 import *

def _auth(title,sub,body,h=900,icon='lock'):
    logo=F('brand',[F('logo',[T('G',18,700,WH)],d='H',w=36,h=36,fill=IND,r=10,main='C',cross='C'),T('GoNix',22,700,TX)],d='H',gap=10,cross='C')
    card_=F('AuthCard',[F('head',[F('ic',[I(icon,22,IND)],d='H',w=48,h=48,fill=INDL,r=12,main='C',cross='C'),T(title,20,700,TX),T(sub,13,400,MU,fw=True)],d='V',gap=8,fw=True)]+body,d='V',gap=18,pad=32,w=420,fill=WH,stroke=BD,r=16,shadow='big')
    return F('Auth/'+title,[logo,card_],d='V',gap=24,w=1440,h=h,fill=BG,main='C',cross='C')

def login():
    return _auth('Sign in','Use your panel account. Accounts are made from the terminal.',[
        field('Username','alice'),field('Password','••••••••••••'),field('Authentication code','123456',hint='From your authenticator app, or a recovery code.'),
        btn('Sign in','primary','lock')],icon='shield-lock')
def login_error():
    return _auth('Sign in','Use your panel account. Accounts are made from the terminal.',[
        callout('bad','Sign-in failed','The user name, password or code is wrong. Too many tries and this address waits a while.'),
        field('Username','alice'),field('Password','••••••••••••'),field('Authentication code','',ph=True),btn('Sign in','primary','lock')],icon='shield-lock')
def closed():
    return _auth('This panel is closed','Ask an administrator to open it from the terminal.',[
        F('code',[mono('sudo gonix web open','#E5E7EB',14)],d='H',pad=[12,16],fill='#111827',r=8,fw=True),
        T('It closes again by itself after the window you choose.',13,400,MU,fw=True)],icon='clock')
def expired():
    return _auth('Your session ended','Sessions last at most 60 minutes. Sign in again to continue.',[btn('Sign in again','primary','lock')],icon='clock')
def force_pw():
    return _auth('Choose a new password','An administrator reset your password. Set your own before you continue.',[
        field('Current password','••••••••••••'),field('New password','',ph=True,hint='At least 12 characters.'),field('Repeat the new password','',ph=True),
        field('Authentication code','',ph=True),btn('Change password','primary','check')],icon='key')

def settings2():
    panel=card('Web panel',[kv('State',badge('Open','ok',True),160),kv('Host name','gonix.example.com',160),kv('Listens on',mono('unix:/run/gonix/web.sock'),160),kv('Mode','Opened from the terminal for a while',160),kv('Login lasts','up to 60 minutes',160),
        T('SIGNED IN NOW',11,600,MU),T('alice (admin) from 192.168.1.20, until 11:45',14,400,'#374151',fw=True)],name='panel')
    cols=[('User',None),('Role',110),('Status',120),('2FA',70),('Last login',200)]
    rows=[[nm('alice'),badge('Admin','info'),badge('Active','ok',True),'On','today 10:31'],[nm('bob'),badge('Viewer','gray'),badge('Active','ok',True),'On','yesterday'],[nm('carol'),badge('Viewer','gray'),badge('Disabled','gray',True),'Off','never']]
    acc=card('Accounts',[callout('info','Accounts are managed from the terminal','gonix web user add | role | disable | reset-password'),table(cols,rows,56)],name='accounts')
    pw=card('Your password',[T('Signed in as alice. Changing it asks for your current password and a code.',14,400,'#374151',fw=True),btn('Change password','secondary','key')],name='pw')
    upd=card('Updates',[srow('Check for a new GoNix once a day','',F('c',[badge('On','ok'),btn('Turn off','secondary',None,True)],d='H',gap=10,cross='C')),srow('Restart the monitoring exporter after an update','',F('c',[badge('On','ok'),btn('Turn off','secondary',None,True)],d='H',gap=10,cross='C'),True)],pad=[8,24],gap=0,name='upd')
    srv=card('This server',[T('Set in the configuration file and changed there.',13,400,MU,fw=True),kv('Nginx config','/etc/nginx',160),kv('sites-available','/etc/nginx/sites-available',160),kv('Certificates','/etc/nginx/certs',160),kv('Backups','/var/backups/gonix (keep 5)',160)],name='srv')
    return page('Settings','Settings','The panel, its accounts and how GoNix is set up',[],[panel,acc,pw,upd,srv],h=1500)
def settings_viewer():
    return page('Settings','Settings','The panel, its accounts and how GoNix is set up',[],[
        card('Web panel',[kv('State',badge('Open','ok',True),160),kv('Host name','gonix.example.com',160)],name='panel'),
        callout('info','Accounts are managed from the terminal','gonix web user ...'),
        card('Updates',[srow('Check for a new GoNix once a day','',F('c',[badge('On','ok'),F('d',[btn('Turn off','secondary',None,True)],d='H',fill='#F3F4F6')],d='H',gap=10,cross='C'),True),T('Viewers cannot change settings.',12,400,MU)],name='upd')],h=800)

def transfer2():
    ex=card('Export',[T('Downloads the hosts, lists, limits and streams GoNix manages as one file. It contains access list password hashes, so keep it private. Panel accounts and keys are never included.',14,400,'#374151',fw=True),btn('Download export','primary','file-export')],name='ex')
    im=card('Import',[T('Choose a file made by Export. You will see every file it would write before anything changes.',14,400,'#374151',fw=True),
        F('drop',[I('upload',24,MU2),T('gonix-export-20261218-103000.tar.gz',14,600,'#374151'),T('1 file chosen',12,400,MU)],d='V',gap=6,pad=28,cross='C',fill='#FAFAFB',stroke='#D1D5DB',r=10,fw=True),
        F('o',[check(False),T('Replace files that differ',14,400,TX)],d='H',gap=10,cross='C'),btn('Review','primary','eye')],name='im')
    return page('Export & Import','Export & Import','Move your GoNix setup to another server',[],[ex,im],h=800)
def import_review():
    diff=F('diff',[mono('+ server {',  '#166534',12),mono('+     server_name app.example.com;','#166534',12),mono('+     listen 80;','#166534',12),mono('+ }','#166534',12)],d='V',gap=2,pad=14,fill='#F0FDF4',r=8,fw=True)
    chg=lambda t,p:F('chg',[F('h',[badge(t,'ok' if t=='Create' else 'warn'),mono(p,TX,13)],d='H',gap=10,cross='C'),diff],d='V',gap=8,pad=14,stroke=BD,r=10,fw=True)
    im=card('Import · review',[T('Nothing is written until you apply. It is tested with nginx -t and undone if the test fails.',13,400,MU,fw=True),chg('Create','/etc/nginx/sites-available/app.example.com'),chg('Create','/etc/nginx/snippets/gonix-ip-office.conf'),
        F('b',[btn('Back','secondary'),btn('Apply','primary','check')],d='H',gap=10,main='MAX',fw=True)],name='review')
    return page('Export & Import','Export & Import','Move your GoNix setup to another server',[],[im],h=800)

def updates2():
    return page('Updates','Updates','Which GoNix is running, and whether a newer one exists',[btn('Check now','secondary','refresh')],[
        card(None,[kv('Running','2.4.0',160),kv('Latest release','2.5.0',160),kv('Status',badge('Update available','info',True),160),kv('Published','3 days ago',160),kv('Daily check','On',160)],name='facts'),
        card('What is new',[T('Release notes of 2.5.0 appear here.',14,400,'#374151',fw=True),T('Release page ↗',14,600,INDD)],name='notes'),
        callout('info','Updating is done from the terminal','sudo gonix update. It checks the download against its checksum and keeps the old version; sudo gonix update --rollback undoes it.')],h=800)

def lab_off():
    return page('Lab','Lab','A second nginx of its own, to try GoNix without touching this server',[],[callout('info','The lab is off','Start the panel with GONIX_LAB=1 in its environment to use it. Nothing has been created.')],h=600)
def lab_none():
    return page('Lab','Lab','A second nginx of its own, to try GoNix without touching this server',[],[card('Status',[T('Set it up once; it starts its own nginx on two spare ports and adds a few hand-written hosts to practise on.',14,400,'#374151',fw=True),btn('Set up the lab','primary','flask')],action=badge('No lab yet','gray'),name='status')],h=600)
def lab_running():
    cols=[('File',None),('Domain',240),('Kind',200)]
    rows=[[mono('app.lab.test.conf'),'app.lab.test','certbot-proxy'],[mono('api.lab.test'),'api.lab.test','proxy'],[mono('static.lab.test'),'static.lab.test','static']]
    st=card('Status',[kv('Directory',mono('/srv/gonix-lab'),140),kv('Ports','8080 / 8443',140),kv('Instance','lab',140),
        F('b',[btn('Stop','secondary','player-stop'),btn('Add test host','secondary','plus'),btn('Reset','secondary','refresh'),btn('Remove','dangerL','trash')],d='H',gap=10)],action=badge('Running','ok',True),name='status')
    return page('Lab','Lab','A second nginx of its own, to try GoNix without touching this server',[],[st,card('Test hosts',[table(cols,rows,52)],name='hosts')],h=900)

def state_empty():
    return page('Rate Limits','Rate Limits','Slow down abusive clients',[btn('Add rate limit','primary','plus')],[
        F('empty',[I('gauge',32,MU2),T('Nothing here yet.',16,600,TX),T('Add your first rate limit to protect a host.',13,400,MU)],d='V',gap=8,pad=48,cross='C',fill=WH,stroke=BD,r=12,fw=True)],h=700)
def state_loading():
    bar=lambda:F('sk',[],d='H',h=40,fill='#EEF0F3',r=8,fw=True)
    return page('Hosts','Hosts','Every site this server answers for',[],[F('skeleton',[bar(),bar(),bar(),bar()],d='V',gap=12,fw=True)],h=700)
def state_error():
    return page('Hosts','Hosts','Every site this server answers for',[],[callout('bad','Could not load this','Cannot reach the panel.',btn('Try again','secondary','refresh',True))],h=700)
def state_viewer():
    return page('Rate Limits','Rate Limits','Slow down abusive clients',[F('d',[btn('Add rate limit','primary','plus')],d='H',fill='#F3F4F6',r=8)],[
        callout('info','You are signed in as a viewer','You can look at everything. Buttons that change something are turned off.'),
        table([('Name',None),('Rate',140),('',44)],[[nm('api'),'10 r/s',F('d',[btn('Delete','dangerL',None,True)],d='H')]],56)],h=700)
