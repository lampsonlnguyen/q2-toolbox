import tempfile
import unittest
import zipfile
import json
from pathlib import Path
from PIL import Image
from build_pack import build, slug
from publish_packs import fingerprint

class PackBuilder(unittest.TestCase):
    def test_pack_with_space_and_previews(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            folder=root/"Anime Girls"
            folder.mkdir()
            Image.new("RGB",(40,20),"red").save(folder/"Red Scene.png")
            Image.new("RGB",(20,40),"blue").save(folder/"blue.jpg")
            pack=slug(folder.name)
            self.assertEqual(pack,"anime-girls")
            before=fingerprint(folder)
            row=build(folder,pack,"1","Anime Girls","pack-anime-girls-1",root)
            self.assertEqual(row.split("\t")[:4],[pack,"Anime Girls","1","2"])
            with zipfile.ZipFile(root/"dist"/(pack+".zip")) as z:
                self.assertEqual(len(z.namelist()),2)
                self.assertTrue(all(x.file_size==240000 for x in z.infolist()))
            self.assertEqual((root/"previews"/(pack+"-1.rgb565")).stat().st_size,15040)
            detail=root/"previews"/pack/"1"
            self.assertEqual((detail/"blue-detail.rgb565").stat().st_size,60160)
            self.assertEqual(len(json.loads((detail/"manifest.json").read_text())["images"]),2)
            self.assertEqual(row,build(folder,pack,"1","Anime Girls","pack-anime-girls-1",root))
            Image.new("RGB",(20,40),"green").save(folder/"blue.jpg")
            self.assertNotEqual(before,fingerprint(folder))
    def test_collision(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            for name in ["A B.png","a-b.png"]:
                Image.new("RGB",(2,2)).save(root/name)
            with self.assertRaises(ValueError):
                build(root,"test","1","Test","pack-test-1",root)

    def test_rgba_pack(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);folder=root/"Space";folder.mkdir()
            Image.new("RGB",(375,320),(19,123,231)).save(folder/"moon.png")
            row=build(folder,"space","2-abc","Space","pack-space-2-abc",root)
            with zipfile.ZipFile(root/"dist"/"space.zip") as z:
                raw=z.read("space-moon.rgba8888")
                self.assertEqual(len(raw),480000)
                self.assertEqual(raw[:4],bytes([19,123,231,255]))
            self.assertEqual((root/"previews"/"space-2-abc.rgb565").stat().st_size,15040)
