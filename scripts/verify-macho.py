"""Check embedded ad-hoc Mach-O CodeDirectory and its SHA-256 page hashes.
Not an Apple Gatekeeper or notarization check."""
import hashlib
import pathlib
import struct
import sys

def verify(path):
    b = pathlib.Path(path).read_bytes()
    assert b[:4] == b'\xcf\xfa\xed\xfe', 'Expected little-endian 64-bit Mach-O'
    ncmds = struct.unpack_from('<I', b, 16)[0]
    pos = 32
    sig = None
    for _ in range(ncmds):
        cmd, size = struct.unpack_from('<II', b, pos)
        assert size >= 8 and pos + size <= len(b)
        if cmd == 0x1d:
            off, length = struct.unpack_from('<II', b, pos + 8)
            assert off + length <= len(b)
            sig = b[off:off+length]
            sigoff = off
        pos += size
    assert sig is not None, 'No LC_CODE_SIGNATURE'
    magic, length, count = struct.unpack_from('>III', sig)
    assert magic == 0xfade0cc0 and length <= len(sig)
    verified = 0
    for i in range(count):
        slot, offset = struct.unpack_from('>II', sig, 12 + i*8)
        m, l = struct.unpack_from('>II', sig, offset)
        if m != 0xfade0c02:
            continue
        cd = sig[offset:offset+l]
        _, _, version, flags, hashes, ident, special, pages, limit = struct.unpack_from('>9I', cd)
        hs, ht, platform, page_shift = struct.unpack_from('>4B', cd, 36)
        if ht not in (2,3) or hs not in (20,32):
            continue
        assert flags & 2, 'Not an ad-hoc CodeDirectory'
        assert limit == sigoff, 'CodeDirectory does not cover entire executable'
        page_size = 1 << page_shift
        assert pages == (limit+page_size-1)//page_size, 'Unexpected page count'
        assert hashes+pages*hs <= len(cd)
        for j in range(pages):
            expected = hashlib.sha256(b[j*page_size:min((j+1)*page_size, limit)]).digest()[:hs]
            assert cd[hashes+j*hs:hashes+(j+1)*hs] == expected, f'Code page {j} hash mismatch'
        verified += 1
    assert verified, 'No verified SHA-256 CodeDirectory'
    print(f'{path}: {verified} ad-hoc SHA-256 CodeDirectory(s), page hashes verified; no publisher trust or notarization claimed.')

for file in sys.argv[1:]:
    verify(file)
