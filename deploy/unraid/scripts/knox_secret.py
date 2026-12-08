"""Read Knox secret bytes into memory without printing their contents."""
import base64
from pathlib import Path
from urllib.parse import quote
import requests

BASE_URL = 'https://192.168.1.176:9443'
DEFAULT_CA = Path.home()/'.config/knox/ca.crt'

class Knox:
    def __init__(self, ca=DEFAULT_CA, base_url=BASE_URL):
        self.base_url = base_url.rstrip('/')
        self.session = requests.Session()
        self.session.trust_env = False
        self.session.verify = str(ca)
    def request(self, method, path, **kw):
        r = self.session.request(method, self.base_url+path, timeout=45, allow_redirects=False, **kw)
        if r.status_code not in (200, 201):
            raise RuntimeError(f'Knox request failed: HTTP {r.status_code}')
        j = r.json()
        if j.get('status') != 'ok':
            raise RuntimeError('Knox returned an API error')
        return j['data']
    def get(self, key):
        body = self.request('GET', '/v0/keys/'+quote(key, safe='')+'/')
        version = next(x for x in body['versions'] if x['status']=='Primary')
        return base64.b64decode(version['data'], validate=True)
    def create(self, key, data):
        self.request('POST','/v0/keys/',data={'id':key,'data':base64.b64encode(data).decode(),'acl':'[]'})
        if self.get(key) != data:
            raise RuntimeError('Knox read-back verification failed')
    def keys(self):
        return self.request('GET','/v0/keys/')

if __name__ == '__main__':
    import argparse, os
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('key');p.add_argument('--output',type=Path);p.add_argument('--verify',action='store_true')
    a=p.parse_args()
    if not a.output and not a.verify:p.error('Use --verify or an explicit --output; secret bytes are never printed')
    data=Knox().get(a.key)
    if a.output:
        fd=os.open(a.output,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(fd,'wb') as f:f.write(data)
        print('Saved private export without overwriting an existing file.')
    else:print('Verified secret retrieval; content not displayed.')
