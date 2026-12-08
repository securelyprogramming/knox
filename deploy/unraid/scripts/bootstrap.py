"""Create private Knox server material once; never print secret values."""
import argparse
import datetime as dt
import ipaddress
import os
from pathlib import Path
import secrets
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.x509.oid import NameOID, ExtendedKeyUsageOID

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--private-dir', type=Path, required=True)
p.add_argument('--server-ip', default='192.168.1.176')
a = p.parse_args()
target = a.private_dir
target.mkdir(mode=0o700, parents=True, exist_ok=True)
if any(target.iterdir()):
    raise SystemExit('Refusing to replace existing server material')
os.chmod(target, 0o700)

def write(name, data):
    fd = os.open(target/name, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, 'wb') as out:
        out.write(data)

def private(key):
    return key.private_bytes(serialization.Encoding.PEM, serialization.PrivateFormat.PKCS8, serialization.NoEncryption())

now = dt.datetime.now(dt.timezone.utc)
ca_key = ec.generate_private_key(ec.SECP256R1())
name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, 'Private Knox LAN CA')])
ca = (x509.CertificateBuilder().subject_name(name).issuer_name(name)
      .public_key(ca_key.public_key()).serial_number(x509.random_serial_number())
      .not_valid_before(now-dt.timedelta(minutes=5)).not_valid_after(now+dt.timedelta(days=1825))
      .add_extension(x509.BasicConstraints(ca=True, path_length=0), critical=True)
      .add_extension(x509.KeyUsage(False, False, False, False, False, True, True, False, False), critical=True)
      .sign(ca_key, hashes.SHA256()))
server_key = ec.generate_private_key(ec.SECP256R1())
cert = (x509.CertificateBuilder().subject_name(x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, 'Knox LAN')]))
        .issuer_name(ca.subject).public_key(server_key.public_key()).serial_number(x509.random_serial_number())
        .not_valid_before(now-dt.timedelta(minutes=5)).not_valid_after(now+dt.timedelta(days=365))
        .add_extension(x509.BasicConstraints(ca=False, path_length=None), critical=True)
        .add_extension(x509.SubjectAlternativeName([x509.IPAddress(ipaddress.ip_address(a.server_ip)), x509.IPAddress(ipaddress.ip_address('127.0.0.1')), x509.DNSName('localhost'), x509.DNSName('knox.local')]), critical=False)
        .add_extension(x509.ExtendedKeyUsage([ExtendedKeyUsageOID.SERVER_AUTH]), critical=False)
        .sign(ca_key, hashes.SHA256()))
write('ca.key', private(ca_key))
write('ca.crt', ca.public_bytes(serialization.Encoding.PEM))
write('server.key', private(server_key))
write('server.crt', cert.public_bytes(serialization.Encoding.PEM))
write('encryption.key', secrets.token_bytes(32))
write('postgres-password', secrets.token_urlsafe(48).encode())
print('Created private CA, server certificate, database password, and encryption key.')
