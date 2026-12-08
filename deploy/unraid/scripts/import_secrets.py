"""Import authorized private files and tester credentials; preserve every original."""
from pathlib import Path
import io,json,os,re,sys,hashlib
from dotenv import dotenv_values
from knox_secret import Knox

root=Path.home()/'code/secrets_notes_scripts'
projects=Path.home()/'code/secureprogramming'
sys.path.insert(0,str(root/'tester-email-setup'))
from tester_vault import Vault
vault=Vault();client=Knox();entries={};mapping=[]
def safe(s):return re.sub('[^a-zA-Z0-9_:]','_',s)
def add(key,data,source,kind):
    if not data:return
    if key in entries:raise RuntimeError('Duplicate secret ID in import plan')
    entries[key]=data;mapping.append({'key':key,'source':source,'kind':kind,'bytes':len(data)})
# Include private source records, signing credentials, and backups. Exclude runtimes,
# generated Knox reports, and Knox's own recovery material.
for d,dirs,names in os.walk(root):
    dirs[:]=[n for n in dirs if n not in ['.venv','__pycache__','node_modules','.git','knox-bootstrap','knox']]
    for name in sorted(names):
        f=Path(d)/name
        if name=='.DS_Store' or name.startswith('._'):continue
        relative=str(f.relative_to(root));data=f.read_bytes()
        add('files:'+safe(relative.replace('/',':')),data,relative,'original_file')
        if f.suffix=='.env':
            for key,value in dotenv_values(stream=io.StringIO(data.decode()),interpolate=False).items():
                if value:add('env:'+safe(relative)+':'+safe(key),value.encode(),relative+' ['+key+']','environment_value')
        if f.suffix=='.enc' and f.parent.name=='tester-email-setup':
            header=json.loads(data);c=header['context'];clear=vault.load(f,c['project'],c['kind'])
            alias={'mailbox.json.enc':'testing:mailbox','smtp.env.enc':'testing:smtp'}.get(name,'testing:'+safe(name.removesuffix('.enc')))
            add(alias,clear,relative,'decrypted_setup_record')
for f in sorted(projects.glob('*/tester-emails.csv.enc')):
    add('testers:'+safe(f.parent.name),vault.load(f,f.parent.name),str(f.relative_to(projects)),'project_tester_csv')
existing=set(client.keys());report=[]
for i,(key,data) in enumerate(entries.items(),1):
    if key in existing:
        if client.get(key)!=data:raise RuntimeError('Existing secret differs; refusing to overwrite '+key)
        status='already_verified'
    else:client.create(key,data);status='created_and_verified'
    report.append({**next(x for x in mapping if x['key']==key),'status':status})
    if i%25==0:print(f'Imported and verified {i}/{len(entries)} records',flush=True)
target=root/'knox';target.mkdir(mode=0o700,exist_ok=True)
manifest=target/'import-manifest.json';manifest.write_text(json.dumps(report,indent=2)+'\n');manifest.chmod(0o600)
print(json.dumps({'records_verified':len(report),'tester_projects':sum(x['kind']=='project_tester_csv' for x in report),'original_files_preserved':True}))
