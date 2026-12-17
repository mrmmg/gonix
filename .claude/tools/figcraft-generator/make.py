import sys;sys.path.insert(0,__import__('os').path.dirname(__import__('os').path.abspath(__file__)))
from p4 import *
from p5 import *
import lib
S=[('01 Dashboard',dashboard),('02 Hosts list',hosts),
('03 Add host · 1 Domain & type',w1),('03 Add host · 2 Upstream',w2),('03 Add host · 3 SSL',w3),('03 Add host · 4 Options',w4),('03 Add host · 5 Review',w5),
('04 Host · Overview',hd_overview),('04 Host · Proxy',hd_proxy),('04 Host · Locations',hd_locations),('04 Host · SSL',hd_ssl),('04 Host · Access & Security',hd_security),('04 Host · Presets',hd_presets),('04 Host · Logs',hd_logs),('04 Host · Config',hd_config),
('04 Host · Modal Redirect',host_modal_redirect),('04 Host · Modal Domain names',host_modal_aliases),('04 Host · Modal Maintenance',host_modal_maint),('04 Host · Modal Delete',host_modal_delete),
('05 Certificates',certs),('05 Certificate detail',cert_detail),('05 Wildcard certificate',wildcard),
('06 Access Lists',access),('06 Access list edit',access_edit),('06 Add user',access_adduser),
('07 IP Lists',iplists),('07 IP list edit',iplist_edit),('08 Real Client IP',realip),('09 Country Blocking',geo),('09 GeoIP setup',geo_setup),
('10 Rate Limits',rates),('10 Rate limit create',rate_edit),('11 Upstream Groups',upstreams),('11 Upstream group edit',upstream_edit),
('12 Stream Proxies',streams),('12 Stream create',stream_edit),('13 Error Pages',errpages),('13 Error pages create',errpage_edit),
('14 Logs',logs),('15 Config Check',check_),('16 History',history),('16 History diff',history_diff),('17 Monitoring',monitoring),('18 Nginx Status',status_),('19 Export & Import',transfer),('20 Updates',updates),('21 Settings',settings),('22 Lab',lab),
('23 Login',login),('23 Login · error',login_error),('23 Panel closed',closed),('23 Session ended',expired),('23 Choose a new password',force_pw),
('21 Settings · web panel and accounts',settings2),('21 Settings · viewer',settings_viewer),
('19 Export & Import · as built',transfer2),('19 Import · review',import_review),('20 Updates · as built',updates2),
('22 Lab · off',lab_off),('22 Lab · none yet',lab_none),('22 Lab · running',lab_running),
('24 State · empty',state_empty),('24 State · loading',state_loading),('24 State · error',state_error),('24 State · viewer',state_viewer)]
frames=[]
for i,(n,fn) in enumerate(S):
    f=fn();f.name=n;f.x=(i%4)*1540;f.y=(i//4)*1300;frames.append(f)
lib.build([('version 1 design',frames)],'/tmp/v1.json')
print(len(S),'screens')
