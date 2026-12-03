import struct
import unittest
from q2_elf import flags, patch, NAN2008

class ElfTest(unittest.TestCase):
    def test_patch_preserves_other_bits_and_bytes(self):
        raw = bytearray(52)
        raw[:7] = b"\x7fELF\x01\x01\x01"
        struct.pack_into("<HH", raw, 16, 2, 8)
        struct.pack_into("<I", raw, 36, 0x50001000)
        result = patch(raw)
        self.assertEqual(flags(result), 0x50001000 | NAN2008)
        self.assertEqual(result[:36], raw[:36])
        self.assertEqual(result[40:], raw[40:])
        self.assertEqual(patch(result), result)

    def test_reject_invalid_elf(self):
        with self.assertRaises(ValueError):
            patch(b"invalid")
