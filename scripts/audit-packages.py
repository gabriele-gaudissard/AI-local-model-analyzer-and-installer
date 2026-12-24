"""Fail closed if a portable package accidentally includes application user data."""
import pathlib,sys,zipfile,json,hashlib
def verify_notice_manifests(z,names):
 verified=0
 for name in names:
  if not name.endswith('llama.cpp-b13170/SOURCE.json'):continue
  source=json.loads(z.read(name));prefix=name.rsplit('/',1)[0]+'/'
  assert source['Tag']=='b13170' and source['Commit']=='b03a763b5bb0d967ca55f371fc2e671c30615855',name
  assert source['Files'],name
  for item in source['Files']:
   p=pathlib.PurePosixPath(item['Path'])
   assert not p.is_absolute() and '..' not in p.parts and '\\' not in item['Path'],item['Path']
   target=prefix+str(p)
   assert hashlib.sha256(z.read(target)).hexdigest()==item['SHA256'],f'Notice integrity mismatch: {target}'
   verified+=1
 return verified

def verify_archive_set(out,manifest):
 labels={'windows-amd64':'Windows-x64','linux-amd64':'Linux-x64','linux-arm64':'Linux-arm64','darwin-amd64':'macOS-Intel','darwin-arm64':'macOS-Apple-Silicon'}
 approved=set(labels)-{'darwin-arm64'}
 channel=manifest.get('Channel','development')
 assert channel in {'stable','development'}, 'Unknown distribution channel'
 assert set(manifest['Assets'])==(approved if channel=='stable' else set(labels)), 'Unexpected approved platforms'
 expected={'LocalAI-v'+manifest['Version']+'-source.zip','THIRD-PARTY-NOTICES.zip'}
 for key in manifest['Assets']:
  expected.update({'LocalAI-Portable-'+labels[key]+'.zip','LocalAI-Portable-Bootstrap-'+labels[key]+'.zip'})
 actual={p.name for p in out.glob('*.zip')}
 assert actual-{'UI-SCREENSHOTS.zip'}==expected, 'Missing or unexpected platform archives: '+str(actual.symmetric_difference(expected))
 if channel=='stable':assert not any('Apple-Silicon' in p.name for p in out.iterdir()), 'Unapproved Apple Silicon asset'

out=pathlib.Path(sys.argv[1]);count=0;verified_notices=0
verify_archive_set(out,json.loads((out/'UPDATE-MANIFEST.json').read_text()))
for archive in out.glob('*.zip'):
 with zipfile.ZipFile(archive) as z:
  names=z.namelist()
  verified=verify_notice_manifests(z,names);verified_notices+=verified
  for name in names:
   p=pathlib.PurePosixPath(name)
   assert not p.is_absolute() and '..' not in p.parts, name
   assert p.suffix.lower() not in {'.gguf','.safetensors','.pth','.pem','.key','.sqlite','.db'}, name
   if archive.name.startswith('LocalAI-Portable-') and not archive.name.startswith('LocalAI-Portable-Bootstrap-'):
    rel=pathlib.PurePosixPath(*p.parts[1:]);parts=rel.parts
    if parts and parts[0]=='.local-ai':parts=parts[1:]
    if not name.endswith('/') and parts and parts[0]=='data' and len(parts)>1:
     assert parts[1] in {'runtime','backend.txt','language.txt','acceleration.txt'}, name
    assert not any(part in {'history-backups','history-state','history-deleted','runtime-home','.git','node_modules'} for part in parts),name
  if archive.name.startswith('LocalAI-Portable-') and not archive.name.startswith('LocalAI-Portable-Bootstrap-'):
   marker=next(n for n in names if n.endswith('/localai-portable.json'))
   assert json.loads(z.read(marker))=={'Schema':1,'ID':'template'}
   top={pathlib.PurePosixPath(n).parts[1] for n in names if len(pathlib.PurePosixPath(n).parts)>1};assert top in [{'.local-ai','Local AI Universal.exe'},{'.local-ai','Local AI Universal'}],top
   assert any(n.endswith('/.local-ai/Restore Launcher.exe') or n.endswith('/.local-ai/Restore Launcher') for n in names)
   assert any(n.endswith('/licenses/llama.cpp-LICENSE') or n.endswith('/licenses/llama.cpp-upstream/LICENSE') for n in names)
   assert verified>0, 'Missing pinned notice provenance: '+archive.name
  if archive.name=='LocalAI-Portable-Windows-x64.zip':
    crt=json.loads((pathlib.Path(__file__).resolve().parents[1]/'windows_crt.json').read_text())
    servers=[n for n in names if n.endswith('/llama-server.exe')]
    assert len(servers)==2, 'Missing CPU/GPU runtime'
    for server in servers:
     base=server.rsplit('/',1)[0]+'/'
     for item in crt['Files']:
      data=z.read(base+item['Name']);assert len(data)==item['Size'] and hashlib.sha256(data).hexdigest()==item['Hash'], 'Missing or damaged app-local CRT: '+item['Name']
 count+=1
assert verified_notices>=18, 'Missing verified upstream license files'
print(f'Audited {count} ZIP packages: relative entries, fresh template identities, no model weights, user-data databases or credential key files; {verified_notices} pinned notice files verified.')
