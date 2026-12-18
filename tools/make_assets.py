#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACCENT="#d6c48f"; ACCENT2="#a3e635"; HERO="stones"; TITLE="ARA 1892 · Pilgrimage and Heritage Routes"; CARDS=[('TOTAL', '113 km'), ('WALKING DAYS', '6'), ('CLIMB', '2,580 m')]
def font(size,bold=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p,size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(t=0.0):
    W,H=1200,750; img=Image.new("RGB",(W,H),(7,11,20)); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=(7+8*y//H,11+12*y//H,20+18*y//H))
    d.ellipse([-200,-240,430,300],fill=hx(ACCENT)+(52,)); d.ellipse([840,430,1380,920],fill=hx(ACCENT2)+(42,))
    d.rounded_rectangle([48,34,620,92],28,fill=(255,255,255,18),outline=(255,255,255,45))
    d.text((72,49),TITLE,font=font(25,True),fill=(240,247,255))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=936+i*72; d.rounded_rectangle([x,34,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+15,51),lab,font=font(20,True),fill=(16,19,28) if i==0 else (225,238,250))
    d.rounded_rectangle([48,150,720,690],32,fill=(255,255,255,15),outline=(255,255,255,50),width=2)
    if HERO=="bunting":
        cols=[(232,121,249),(251,191,36),(56,189,248),(74,222,128),(244,114,182)]
        for row,y0 in enumerate([210,320]):
            pts=[(80+i*8,y0+46*math.sin(i/14+row)) for i in range(76)]; d.line(pts,fill=(255,255,255,170),width=3)
            for i in range(9):
                x=100+i*68; y=y0+40*math.sin(i*1.05+row)+6*math.sin(t*6+i)
                d.polygon([(x,y),(x+42,y+8),(x+21,y+62)],fill=cols[(i+row)%5]+(235,))
        for i in range(5): d.ellipse([130+i*120,540,190+i*120,600],fill=cols[i])
    elif HERO=="stadium":
        d.ellipse([90,220,680,620],fill=(11,46,26),outline=hx(ACCENT),width=6)
        d.ellipse([180,300,590,545],outline=(255,255,255,110),width=4)
        d.ellipse([300,365,470,480],outline=(255,255,255,170),width=4)
        d.line([(385,300),(385,545)],fill=(255,255,255,170),width=4)
        d.pieslice([90,220,680,620],300,345,fill=hx(ACCENT)+(230,))
        d.text((520,300),"AWAY",font=font(26,True),fill=(4,21,10))
        r=16+int(5*t); d.ellipse([385-r,422-r,385+r,422+r],fill=(255,255,255))
    elif HERO=="stones":
        stones=[(385,620,120,36),(350,520,100,32),(430,430,84,28),(365,345,68,24),(405,272,54,20),(385,212,42,17)]
        for i,(x,y,rx,ry) in enumerate(stones):
            d.ellipse([x-rx,y-ry,x+rx,y+ry],fill=(120+i*18,104+i*16,70+i*14),outline=(255,255,255,120),width=3)
        d.polygon([(90,660),(220,330),(320,660)],fill=(255,255,255,16)); d.polygon([(470,660),(590,300),(690,660)],fill=(255,255,255,12))
    elif HERO=="arch":
        d.rectangle([170,300,225,660],fill=(124,90,54)); d.rectangle([545,300,600,660],fill=(124,90,54))
        d.rounded_rectangle([110,215,660,300],18,fill=(138,101,60),outline=hx(ACCENT),width=4)
        d.text((190,242),"NATIONAL PARK",font=font(34,True),fill=(247,254,231))
        d.polygon([(225,660),(360,430),(410,430),(545,660)],fill=hx(ACCENT)+(60,))
        d.polygon([(255,560),(310,430),(365,560)],fill=(54,83,20)); d.polygon([(420,560),(475,420),(530,560)],fill=(63,97,18))
        d.ellipse([355,340,415,400],fill=(245,158,11))
    else:
        for i in range(8):
            d.line([(90+i*78,665),(330+i*26,235)],fill=hx(ACCENT)+(130+12*i,),width=10)
        pts=[(70+i*8,620-70*math.sin(i/16+t*3)) for i in range(80)]; d.line(pts,fill=hx(ACCENT2),width=7)
        for i in range(7): d.ellipse([120+i*82,560-i*16,162+i*82,602-i*16],fill=(126,34,206),outline=(233,213,255),width=3)
        d.ellipse([560,190,640,270],fill=(251,191,36))
    # animated progress sweep so every demo.gif truly moves
    d.rounded_rectangle([48,706,1152,722],8,fill=(255,255,255,28))
    d.rounded_rectangle([48,706,48+1104*t,722],8,fill=hx(ACCENT))
    cx=90+1020*t; d.ellipse([cx-13,694,cx+13,720],fill=hx(ACCENT2),outline=(255,255,255),width=3)
    for i,(lab,val) in enumerate(CARDS):
        y=150+i*178; d.rounded_rectangle([756,y,1152,y+150],28,fill=(255,255,255,18),outline=(255,255,255,45))
        d.text((788,y+24),lab,font=font(20,True),fill=hx(ACCENT)); d.text((788,y+62),val,font=font(42,True),fill=(255,255,255))
    return img
if __name__=="__main__":
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/8) for i in range(8)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=220,loop=0)
    print("wrote assets/print.png assets/demo.gif")
