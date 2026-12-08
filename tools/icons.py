from pathlib import Path
import sys
from PIL import Image, ImageDraw
out=Path(sys.argv[1])
for name,size in (("icon.png",52),("icon-40.png",40),("pane.png",96)):
    im=Image.new("RGBA",(size,size))
    d=ImageDraw.Draw(im)
    a=size//8
    ink="white" if name=="pane.png" else "#dbeafa"
    if name!="pane.png":
        d.rounded_rectangle((a,a,size-a-1,size-a-1),radius=a,fill="#24394d")
    for i,y in enumerate((size*3//10,size//2,size*7//10)):
        d.line((size//4,y,size*3//4,y),fill=ink,width=max(2,size//18))
        x=(size*(4 if i%2==0 else 6))//10
        rad=max(3,size//12)
        d.ellipse((x-rad,y-rad,x+rad,y+rad),fill=ink)
    im.save(out/name)
