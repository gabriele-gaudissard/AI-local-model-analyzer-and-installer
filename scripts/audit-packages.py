"""Fail closed if a portable package accidentally includes application user data."""
import pathlib,sys,zipfile,json,hashlib
out=pathlib.Path(sys.argv[1]);count=0
for archive in out.glob('*.zip'):
 with zipfile.ZipFile(archive) as z:
  names=z.namelist()
  for name in names:
   p=pathlib.PurePosixPath(name)
   assert not p.is_absolute() and '..' not in p.parts, name
   assert p.suffix.lower() not in {'.gguf','.safetensors','.pth','.pem','.key','.sqlite','.db'}, name
   if archive.name.startswith('LocalAI-Portable-') and not archive.name.startswith('LocalAI-Portable-Bootstrap-'):
    rel=pathlib.PurePosixPath(*p.parts[1:]);parts=rel.parts
    if parts and parts[0]=='data' and len(parts)>1:
     assert parts[1] in {'runtime','backend.txt','language.txt','acceleration.txt'}, name
    assert not any(part in {'history-backups','history-state','history-deleted','runtime-home','.git','node_modules'} for part in parts),name
  if archive.name.startswith('LocalAI-Portable-') and not archive.name.startswith('LocalAI-Portable-Bootstrap-'):
   marker=next(n for n in names if n.endswith('/localai-portable.json'))
   assert json.loads(z.read(marker))=={'Schema':1,'ID':'template'}
   assert any(n.endswith('/licenses/llama.cpp-LICENSE') or n.endswith('/licenses/llama.cpp-upstream/LICENSE') for n in names)
 count+=1
assert count>=11, 'Expected five full, five bootstrap and one source package'
print(f'Audited {count} ZIP packages: relative entries, fresh template identities, no model weights, user-data databases or credential key files.')
