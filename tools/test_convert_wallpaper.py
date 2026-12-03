import tempfile
import unittest
from pathlib import Path
from PIL import Image
from convert_wallpaper import convert, save, palette_colors

class Conversion(unittest.TestCase):
    def test_sizes_and_raw(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"source.png"
            Image.new("RGB",(60,40),"red").save(p)
            for size in [(375,320),(320,375)]:
                im=convert(p,size)
                self.assertEqual(im.size,size)
                out=Path(tmp)/"out.rgb565"
                save(im,out)
                self.assertEqual(out.read_bytes(), b"\x00\xf8"*(375*320))

    def test_palette_and_pixels(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"source.png"
            im=Image.new("RGB",(80,60))
            im.putdata([(x*3,y*4,100) for y in range(60) for x in range(80)])
            im.save(p)
            palette=palette_colors("#000000,#ffffff")
            result=convert(p,(80,60),pixel_size=4,palette=palette)
            self.assertTrue(set(result.getdata()) <= set(palette))
            self.assertEqual(result.getpixel((0,0)),result.getpixel((3,3)))
            adaptive=convert(p,colors=8)
            self.assertLessEqual(len(adaptive.getcolors(256)),8)

if __name__=="__main__":
    unittest.main()
