import json,re,math
RAW=json.load(open(''+__import__('os').path.dirname(__file__)+'/tabler-icons.json'))['icons']
def _shape2path(tag,a):
    g=lambda k,d=0:float(a.get(k,d))
    if tag=='path':return a['d']
    if tag=='circle':
        cx,cy,r=g('cx'),g('cy'),g('r');return f"M{cx-r} {cy}a{r} {r} 0 1 0 {2*r} 0a{r} {r} 0 1 0 {-2*r} 0z"
    if tag=='ellipse':
        cx,cy,rx,ry=g('cx'),g('cy'),g('rx'),g('ry');return f"M{cx-rx} {cy}a{rx} {ry} 0 1 0 {2*rx} 0a{rx} {ry} 0 1 0 {-2*rx} 0z"
    if tag=='rect':
        x,y,w,h=g('x'),g('y'),g('width'),g('height');r=min(g('rx',a.get('ry',0)),w/2,h/2)
        if r==0:return f"M{x} {y}h{w}v{h}h{-w}z"
        return f"M{x+r} {y}h{w-2*r}a{r} {r} 0 0 1 {r} {r}v{h-2*r}a{r} {r} 0 0 1 {-r} {r}h{-(w-2*r)}a{r} {r} 0 0 1 {-r} {-r}v{-(h-2*r)}a{r} {r} 0 0 1 {r} {-r}z"
    if tag=='line':return f"M{g('x1')} {g('y1')}L{g('x2')} {g('y2')}"
    if tag in('polyline','polygon'):
        p=a['points'].replace(',',' ').split();pts=[f"{p[i]} {p[i+1]}" for i in range(0,len(p),2)]
        return 'M'+'L'.join(pts)+('z' if tag=='polygon' else '')
    return ''
def icon_path(name):
    b=RAW[name]['body'];out=[]
    for m in re.finditer(r'<(\w+)([^>]*?)/?>',b):
        tag=m.group(1);a=dict(re.findall(r'([\w-]+)="([^"]*)"',m.group(2)))
        if tag in('g',):continue
        p=_shape2path(tag,a)
        if p:out.append(p)
    return ' '.join(out)
_n=[0]
def nid():
    _n[0]+=1;return f"1:{_n[0]}"
def rgb(h):
    h=h.lstrip('#');
    if len(h)==3:h=''.join(c*2 for c in h)
    a=int(h[6:8],16)/255 if len(h)==8 else 1
    return {"r":int(h[0:2],16)/255,"g":int(h[2:4],16)/255,"b":int(h[4:6],16)/255,"a":a}
def solid(h):return [{"type":"SOLID","color":rgb(h)}]
class N:
    def __init__(_self,**k):_self.__dict__.update(k)
def F(name,ch=(),d='V',gap=0,pad=0,fill=None,stroke=None,sw=1,r=0,w=None,h=None,fw=False,fh=False,main='MIN',cross='MIN',clip=False,shadow=False,x=None,y=None,wrap=False,sides=None):
    return N(t='F',name=name,ch=[c for c in ch if c is not None],d=d,gap=gap,pad=pad,fill=fill,stroke=stroke,sw=sw,r=r,w=w,h=h,fw=fw,fh=fh,main=main,cross=cross,clip=clip,shadow=shadow,x=x,y=y,sides=sides)
def T(s,size=14,wt=400,c='#111827',w=None,fw=False,x=None,y=None,al='LEFT',name=None,lh=None,mono=False):
    return N(t='T',s=s,size=size,wt=wt,c=c,w=w,fw=fw,x=x,y=y,al=al,name=name or s[:40],lh=lh,mono=mono)
def I(name,size=20,c='#6B7280',x=None,y=None):
    return N(t='I',icon=name,size=size,c=c,x=x,y=y)
def R(w,h,fill,r=0,x=None,y=None,fwid=False,name='Rect',stroke=None):
    return N(t='R',w=w,h=h,fill=fill,r=r,x=x,y=y,fw=fwid,name=name,stroke=stroke)
def ser(n,par=None,ox=0,oy=0):
    pd=par.d if par is not None and par.t=='F' else None
    ab={"x":ox+(n.x or 0),"y":oy+(n.y or 0)}
    def place(o):
        o["relativeTransform"]=[[1,0,n.x or 0],[0,1,n.y or 0]]
        if pd:
            if getattr(n,'fw',False) and pd=='H':o["layoutGrow"]=1
            if getattr(n,'fw',False) and pd=='V':o["layoutAlign"]="STRETCH"
            if getattr(n,'fh',False) and pd=='V':o["layoutGrow"]=1
            if getattr(n,'fh',False) and pd=='H':o["layoutAlign"]="STRETCH"
        return o
    if n.t=='T':
        wd=n.w or 100
        o={"id":nid(),"name":n.name,"type":"TEXT","characters":n.s,"fills":solid(n.c),
           "style":{"fontFamily":"DejaVu Sans Mono" if n.mono else "Inter","fontSize":n.size,"fontWeight":n.wt,"textAlignHorizontal":n.al,"textAutoResize":"HEIGHT" if (n.w or n.fw) else "WIDTH_AND_HEIGHT"},
           "absoluteBoundingBox":{**ab,"width":wd,"height":n.size*1.4},"size":{"x":wd,"y":n.size*1.4}}
        if n.lh:o["style"]["lineHeightPx"]=n.lh
        return place(o)
    if n.t=='I':
        s=n.size;sc=s/24
        v={"id":nid(),"name":n.icon,"type":"VECTOR","fills":[],"strokes":solid(n.c),"strokeWeight":2*sc if False else 2,"strokeCap":"ROUND","strokeJoin":"ROUND",
           "fillGeometry":[{"path":icon_path(n.icon),"windingRule":"NONZERO"}],"size":{"x":24,"y":24},
           "relativeTransform":[[sc,0,0],[0,sc,0]],"absoluteBoundingBox":{**ab,"width":s,"height":s}}
        o={"id":nid(),"name":"icon/"+n.icon,"type":"FRAME","fills":[],"size":{"x":s,"y":s},"clipsContent":False,"absoluteBoundingBox":{**ab,"width":s,"height":s},"children":[v]}
        return place(o)
    if n.t=='R':
        o={"id":nid(),"name":n.name,"type":"RECTANGLE","fills":solid(n.fill) if n.fill else [],"cornerRadius":n.r,"size":{"x":n.w,"y":n.h},"absoluteBoundingBox":{**ab,"width":n.w,"height":n.h}}
        if n.stroke:o["strokes"]=solid(n.stroke);o["strokeWeight"]=1;o["strokeAlign"]="INSIDE"
        return place(o)
    w=n.w or 10;h=n.h or 10
    o={"id":nid(),"name":n.name,"type":"FRAME","fills":solid(n.fill) if n.fill else [],"clipsContent":n.clip,"cornerRadius":n.r,"size":{"x":w,"y":h},"absoluteBoundingBox":{**ab,"width":w,"height":h}}
    if n.stroke:
        o["strokes"]=solid(n.stroke);o["strokeWeight"]=n.sw;o["strokeAlign"]="INSIDE"
        if n.sides:
            o["individualStrokeWeights"]={"top":n.sw if 't' in n.sides else 0,"right":n.sw if 'r' in n.sides else 0,"bottom":n.sw if 'b' in n.sides else 0,"left":n.sw if 'l' in n.sides else 0}
    if n.shadow:o["effects"]=[{"type":"DROP_SHADOW","color":rgb('#1018280F'),"offset":{"x":0,"y":1},"radius":3,"visible":True},{"type":"DROP_SHADOW","color":rgb('#10182814'),"offset":{"x":0,"y":8},"radius":24,"visible":True}] if n.shadow=='big' else [{"type":"DROP_SHADOW","color":rgb('#1018280A'),"offset":{"x":0,"y":1},"radius":2,"visible":True}]
    if n.d in('H','V'):
        p=n.pad if isinstance(n.pad,(list,tuple)) else [n.pad]*4
        if len(p)==2:p=[p[0],p[1],p[0],p[1]]
        mp={'MIN':'MIN','C':'CENTER','MAX':'MAX','SB':'SPACE_BETWEEN'}
        o.update({"layoutMode":"HORIZONTAL" if n.d=='H' else "VERTICAL","itemSpacing":n.gap,"paddingTop":p[0],"paddingRight":p[1],"paddingBottom":p[2],"paddingLeft":p[3],
                  "primaryAxisAlignItems":mp[n.main],"counterAxisAlignItems":mp[n.cross] if n.cross!='SB' else 'MIN'})
        fixW=n.w is not None or (n.fw and par is not None);fixH=n.h is not None or (getattr(n,'fh',False) and par is not None)
        fixW=n.w is not None or (par is not None and ((n.fw and pd=='V') or (n.fw and pd=='H')))
        fixH=n.h is not None or (par is not None and getattr(n,'fh',False))
        if n.d=='H':o["primaryAxisSizingMode"]="FIXED" if fixW else "AUTO";o["counterAxisSizingMode"]="FIXED" if fixH else "AUTO"
        else:o["primaryAxisSizingMode"]="FIXED" if fixH else "AUTO";o["counterAxisSizingMode"]="FIXED" if fixW else "AUTO"
    o["children"]=[ser(c,n,ab["x"],ab["y"]) for c in n.ch]
    return place(o)
def build(pages,out):
    doc={"name":"gonix","document":{"id":"0:0","name":"Document","type":"DOCUMENT","children":[]},"components":{},"styles":{},"schemaVersion":0}
    for pname,frames in pages:
        ch=[ser(f) for f in frames]
        doc["document"]["children"].append({"id":nid(),"name":pname,"type":"CANVAS","backgroundColor":rgb('#EDEFF3'),"children":ch})
    json.dump(doc,open(out,'w'))
