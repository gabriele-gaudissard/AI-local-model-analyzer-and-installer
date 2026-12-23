"""Extract app-local DLLs from the hash-pinned original Microsoft download.

Packaging uses the runner's libarchive CAB reader. End-user Windows bootstrap
uses the operating system's expand.exe. Neither executes the Microsoft installer.
"""
import ctypes as c
import ctypes.util
import hashlib
import json
import pathlib
import urllib.request

SOURCE = pathlib.Path(__file__).resolve().parents[1]
MANIFEST = json.loads((SOURCE / 'windows_crt.json').read_text())


def cab_members(archive, wanted):
    lib = c.CDLL(ctypes.util.find_library('archive'))
    signatures = {
        'archive_read_new': ([], c.c_void_p),
        'archive_read_support_format_cab': ([c.c_void_p], c.c_int),
        'archive_read_open_filename': ([c.c_void_p, c.c_char_p, c.c_size_t], c.c_int),
        'archive_read_next_header': ([c.c_void_p, c.POINTER(c.c_void_p)], c.c_int),
        'archive_entry_pathname': ([c.c_void_p], c.c_char_p),
        'archive_read_data': ([c.c_void_p, c.c_void_p, c.c_size_t], c.c_ssize_t),
        'archive_read_free': ([c.c_void_p], c.c_int),
    }
    for name, (args, result) in signatures.items():
        fn = getattr(lib, name); fn.argtypes = args; fn.restype = result
    reader = lib.archive_read_new()
    found = {}
    try:
        assert lib.archive_read_support_format_cab(reader) == 0
        assert lib.archive_read_open_filename(reader, str(archive).encode(), 65536) == 0
        entry = c.c_void_p()
        while (status := lib.archive_read_next_header(reader, c.byref(entry))) == 0:
            name = lib.archive_entry_pathname(entry).decode('utf-8')
            if name not in wanted: continue
            assert name not in found, 'Duplicate CAB member'
            data = bytearray(); buffer = c.create_string_buffer(65536)
            while (count := lib.archive_read_data(reader, buffer, len(buffer))) > 0:
                data.extend(buffer.raw[:count])
                assert len(data) <= 32 * 1024 * 1024, 'Oversized CAB member'
            assert count == 0, 'CAB extraction failed'
            found[name] = bytes(data)
        assert status == 1 and set(found) == set(wanted), 'Missing or invalid CAB payload'
    finally:
        lib.archive_read_free(reader)
    return found


def prepare(cache):
    m = MANIFEST
    archive = cache / ('Microsoft-VC-' + m['Version'] + '-x64.exe')
    def valid():
        return archive.is_file() and archive.stat().st_size == m['Size'] and hashlib.sha256(archive.read_bytes()).hexdigest() == m['Hash']
    if not valid(): urllib.request.urlretrieve(m['URL'], archive)
    assert valid(), 'Microsoft installer integrity failed'
    container = cache / 'microsoft-crt-container.cab'
    with archive.open('rb') as stream:
        stream.seek(m['ContainerOffset']); data = stream.read(m['ContainerSize'])
    assert len(data) == m['ContainerSize'] and data.startswith(b'MSCF')
    container.write_bytes(data)
    payload = cab_members(container, {m['Payload']})[m['Payload']]
    assert hashlib.sha256(payload).hexdigest() == m['PayloadHash']
    inner = cache / 'microsoft-crt-x64.cab'; inner.write_bytes(payload)
    files = cab_members(inner, {f['Source'] for f in m['Files']})
    result = {}
    for item in m['Files']:
        data = files[item['Source']]
        assert len(data) == item['Size'] and hashlib.sha256(data).hexdigest() == item['Hash'], item['Name']
        result[item['Name']] = data
    return result


if __name__ == '__main__':
    import sys
    cache = pathlib.Path(sys.argv[1]); cache.mkdir(parents=True, exist_ok=True)
    print('Verified', len(prepare(cache)), 'unmodified Microsoft x64 app-local DLLs; installer not executed.')
