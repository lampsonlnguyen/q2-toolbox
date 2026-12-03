from pathlib import Path
import sys
from PIL import Image, ImageDraw
out=Path(sys.argv[1])
for name,size in (("icon.png",52),("icon-40.png",40),("pane.png",96)):
    im=Image.new("RGBA",(size,size))
    d=ImageDraw.Draw(im)
    a=size//8
    if name=="pane.png":
        d.rounded_rectangle((a,a,size-a-1,size-a-1),radius=a,outline="white",width=max(2,a//2))
        d.polygon([(a*2,size-a*2),(size//2,size//3),(size-a*2,size-a*2)],fill="white")
    else:
        d.rounded_rectangle((a,a,size-a-1,size-a-1),radius=a,fill="#24394d")
        d.ellipse((size*5//8,size//4,size*3//4,size*3//8),fill="#f4d6a2")
        d.polygon([(a*2,size-a*2),(size//2,size//3),(size-a*2,size-a*2)],fill="#77cbda")
    im.save(out/name)
