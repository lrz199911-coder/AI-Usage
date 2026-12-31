"""Pack the app icon frames rendered by app_icon.go (TestExportAppIconFrames)
into AIQuotaFloat.ico / AIQuotaFloat_runtime.ico and rewrite the icon data in
rsrc_windows_amd64.syso (RT_ICON 1..8 + RT_GROUP_ICON 1), keeping the COFF
resource tree and relocations. No external resource compiler needed.

usage: python3 tools/build_icon.py <frames_dir>
"""
import io, struct, sys
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
frames = Path(sys.argv[1])
sizes = [16, 20, 24, 32, 48, 64, 128, 256]
blobs = []
for sz in sizes:
    im = Image.open(frames / f'icon-{sz}.png').convert('RGBA')
    assert im.size == (sz, sz), im.size
    b = io.BytesIO(); im.save(b, format='PNG', optimize=True)
    blobs.append(b.getvalue())

ico = bytearray(struct.pack('<HHH', 0, 1, len(blobs)))
pos = 6 + 16 * len(blobs)
for sz, blob in zip(sizes, blobs):
    d = 0 if sz == 256 else sz
    ico += struct.pack('<BBBBHHII', d, d, 0, 0, 1, 32, len(blob), pos)
    pos += len(blob)
ico += b''.join(blobs)
(ROOT / 'AIQuotaFloat.ico').write_bytes(ico)
(ROOT / 'AIQuotaFloat_runtime.ico').write_bytes(ico)

group = bytearray(struct.pack('<HHH', 0, 1, len(blobs)))
for i, (sz, blob) in enumerate(zip(sizes, blobs), start=1):
    d = 0 if sz == 256 else sz
    group += struct.pack('<BBBBHHIH', d, d, 0, 0, 1, 32, len(blob), i)

syso = ROOT / 'rsrc_windows_amd64.syso'
old = syso.read_bytes()
machine, nsec, ts, pSym, nSym, opt, ch = struct.unpack_from('<HHIIIHH', old, 0)
assert machine == 0x8664 and nsec == 1 and nSym == 1
name, _, _, szRaw, rawPtr, relocPtr, _, numReloc, _, flags = struct.unpack_from('<8sIIIIIIHHI', old, 20)
assert name.rstrip(b'\0') == b'.rsrc' and rawPtr == 60 and numReloc == 9
newData = bytearray(old[rawPtr:rawPtr + 0x1f0])  # directory tree + 9 data entries
for i, blob in enumerate(blobs + [bytes(group)]):
    while len(newData) % 4: newData.append(0)
    off = len(newData)
    newData += blob
    struct.pack_into('<IIII', newData, 0x160 + i * 16, off, len(blob), 0, 0)
while len(newData) % 4: newData.append(0)
relocs = old[relocPtr:relocPtr + numReloc * 10]
sym = old[pSym:]
newRelocPtr = rawPtr + len(newData)
newSymPtr = newRelocPtr + len(relocs)
hdr = struct.pack('<HHIIIHH', machine, nsec, ts, newSymPtr, nSym, opt, ch)
sec = struct.pack('<8sIIIIIIHHI', name, 0, 0, len(newData), rawPtr, newRelocPtr, 0, numReloc, 0, flags)
syso.write_bytes(hdr + sec + newData + relocs + sym)
print('frames', [(s, len(b)) for s, b in zip(sizes, blobs)], 'ico', len(ico), 'syso', len(hdr + sec + newData + relocs + sym))
