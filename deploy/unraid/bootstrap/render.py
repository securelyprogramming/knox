"""Render public installers with hashes of the exact built client artifacts."""
import hashlib
from pathlib import Path
import sys
assets = Path(sys.argv[1])
def digest(name):
    return hashlib.sha256((assets / name).read_bytes()).hexdigest()
for label, goos, osname in [('macos','darwin','Darwin'),('ubuntu','linux','Linux'),('windows','windows','Windows')]:
    ext = '.exe' if goos == 'windows' else ''
    template = Path('bootstrap/setup-windows.ps1.in' if ext else 'bootstrap/setup-unix.sh.in').read_text()
    template = template.replace('@OS@', osname).replace('@GOOS@', goos)
    for arch in ('amd64','arm64'):
        template = template.replace('@'+arch.upper()+'_SHA@',digest(f'knox-{goos}-{arch}{ext}'))
    (assets / f'setup-{label}{".ps1" if ext else ".sh"}').write_text(template)
names = sorted(p.name for p in assets.iterdir() if p.name != 'SHA256SUMS.txt')
(assets / 'SHA256SUMS.txt').write_text(''.join(f'{digest(name)}  {name}\n' for name in names))
