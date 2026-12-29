"""Build unsigned DSM 7.2 x86_64 diagnostic SPKs using Go and Python's standard library."""
import gzip
import hashlib
import io
import json
import math
import os
from pathlib import Path
import struct
import subprocess
import tarfile
import tempfile
import zlib

ROOT = Path(__file__).resolve().parent
DIST = ROOT.parent.parent / 'dist'
SIZES = (16, 24, 32, 48, 64, 72, 128, 256)


def icon(size):
    # A forked commit graph inside a rounded square in a 64-unit coordinate system.
    def pixel(x, y):
        if math.hypot(max(abs(x - 32) - 16, 0), max(abs(y - 32) - 16, 0)) > 15:
            return (0, 0, 0, 0)
        for cx, cy in ((21, 17), (21, 47), (44, 21)):
            r = math.hypot(x - cx, y - cy)
            if r < 7:
                return (29, 51, 74, 255) if r < 3 else (98, 244, 205, 255)
        if ((abs(x - 21) < 2.4 and 17 < y < 47) or
                (abs(x - 44) < 2.4 and 21 < y < 26) or
                (21 < x < 46 and abs(y - (36 - 10 * ((x - 21) / 23)**3)) < 2.6)):
            return (239, 251, 255, 255)
        return (15, 33 + int(y * .5), 57 + int(x * .5), 255)

    raw = bytearray()
    for y in range(size):
        raw.append(0)
        for x in range(size):
            samples = [pixel((x + (u+.5)/3)*64/size, (y + (v+.5)/3)*64/size)
                       for u in range(3) for v in range(3)]
            raw.extend(sum(channel)//9 for channel in zip(*samples))

    def chunk(tag, data):
        return struct.pack('>I', len(data)) + tag + data + struct.pack('>I', zlib.crc32(tag+data))

    return (b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', size, size, 8, 6, 0, 0, 0))
            + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b''))


def archive(files):
    stream = io.BytesIO()
    with tarfile.open(fileobj=stream, mode='w', format=tarfile.USTAR_FORMAT) as tar:
        seen = set()
        for path, (data, mode) in files.items():
            for parent in reversed(Path(path).parents):
                if str(parent) != '.' and parent not in seen:
                    folder = tarfile.TarInfo(str(parent))
                    folder.type, folder.mode = tarfile.DIRTYPE, 0o755
                    tar.addfile(folder)
                    seen.add(parent)
            info = tarfile.TarInfo(path)
            info.size, info.mode = len(data), mode
            tar.addfile(info, io.BytesIO(data))
    return stream.getvalue()


def build(version, icons):
    with tempfile.TemporaryDirectory() as work:
        binary = Path(work) / 'ozigitbackup'
        subprocess.run(['go', 'build', '-trimpath', '-buildvcs=false',
                        '-ldflags', f'-s -w -buildid= -X main.version={version}',
                        '-o', binary, '.'], cwd=ROOT, check=True,
                       env=dict(os.environ, GOOS='linux', GOARCH='amd64', GOAMD64='v1', CGO_ENABLED='0'))
        files = {'bin/ozigitbackup': (binary.read_bytes(), 0o755)}
    for name in ('config', 'index.html', 'status.js', 'style.css', 'status.cgi'):
        files['ui/'+name] = ((ROOT/'ui'/name).read_bytes(), 0o755 if name.endswith('.cgi') else 0o644)
    for size, data in icons.items():
        files[f'ui/images/app_{size}.png'] = (data, 0o644)
    goroot = Path(subprocess.check_output(['go', 'env', 'GOROOT'], text=True).strip())
    license_path = goroot / 'LICENSE'
    if not license_path.exists() and goroot.name == 'libexec':
        license_path = goroot.parent / 'LICENSE'
    files['licenses/Go.txt'] = (license_path.read_bytes(), 0o644)
    payload = gzip.compress(archive(files), mtime=0)
    metadata = dict(package='OziGitBackup', version=version, displayname='OziGitBackup',
                    description='Native service diagnostics only. No GitHub connections or backups.',
                    arch='x86_64', os_min_ver='7.2-64570', maintainer='Ozinka',
                    dsmuidir='ui', dsmappname='com.ozinka.OziGitBackup',
                    ctl_stop='yes', ctl_uninstall='yes',
                    checksum=hashlib.md5(payload, usedforsecurity=False).hexdigest())
    info = ''.join(f'{key}="{value}"\n' for key, value in metadata.items()).encode()
    package = {'INFO': (info, 0o644), 'package.tgz': (payload, 0o644),
               'conf/privilege': ((ROOT/'conf/privilege').read_bytes(), 0o644),
               'PACKAGE_ICON.PNG': (icons[64], 0o644), 'PACKAGE_ICON_256.PNG': (icons[256], 0o644),
               'scripts/start-stop-status': ((ROOT/'scripts/start-stop-status').read_bytes(), 0o755)}
    for hook in ('preinst','postinst','preuninst','postuninst','preupgrade','postupgrade'):
        package['scripts/'+hook] = (b'#!/bin/sh\nexit 0\n', 0o755)
    path = DIST / f'OziGitBackup-{version}-x86_64.spk'
    path.write_bytes(archive(package))
    verify(path, metadata)
    return hashlib.sha256(path.read_bytes()).hexdigest()+'  '+path.name+'\n'


def verify(path, metadata):
    with tarfile.open(path, 'r:') as tar:
        for entry in tar:
            if entry.name.startswith('scripts/'):
                assert entry.mode == 0o755
                subprocess.run(['/bin/sh','-n'], input=tar.extractfile(entry).read(), check=True)
        assert json.load(tar.extractfile('conf/privilege'))['defaults']['run-as'] == 'package'
        payload = tar.extractfile('package.tgz').read()
        assert hashlib.md5(payload, usedforsecurity=False).hexdigest() == metadata['checksum']
    with tarfile.open(fileobj=io.BytesIO(payload), mode='r:gz') as tar:
        config = json.load(tar.extractfile('ui/config'))['.url'][metadata['dsmappname']]
        assert config['url'] == '3rdparty/OziGitBackup/index.html' and not config['allUsers']
        for size in SIZES:
            image = tar.extractfile('ui/'+config['icon'].format(size)).read()
            assert struct.unpack_from('>II', image, 16) == (size,size)
        assert tar.getmember('ui/status.cgi').mode == tar.getmember('bin/ozigitbackup').mode == 0o755
        elf = tar.extractfile('bin/ozigitbackup').read()
        assert elf[:6] == b'\x7fELF\x02\x01' and struct.unpack_from('<H',elf,18)[0] == 62
        start = struct.unpack_from('<Q',elf,32)[0]
        width,count = struct.unpack_from('<HH',elf,54)
        assert not any(struct.unpack_from('<I',elf,start+i*width)[0] in (2,3) for i in range(count))


if __name__ == '__main__':
    DIST.mkdir(exist_ok=True)
    icons = {size: icon(size) for size in SIZES}
    checks = ''.join(build(v, icons) for v in ('0.1.0-1','0.1.0-2'))
    (DIST/'OziGitBackup-SHA256SUMS').write_text(checks)
    print(checks)
