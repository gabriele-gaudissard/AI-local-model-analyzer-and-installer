"""Synthetic ZIP regression fixtures; these are not real portable package tests."""
import json,pathlib,subprocess,sys,tempfile,zipfile

repo=pathlib.Path(__file__).resolve().parents[1]
base=repo/'licenses/llama.cpp-b13170'
source=json.loads((base/'SOURCE.json').read_text())
prefix='fixture/licenses/llama.cpp-b13170/'
files={prefix+'SOURCE.json':(base/'SOURCE.json').read_bytes()}
files.update({prefix+item['Path']:(base/item['Path']).read_bytes() for item in source['Files']})
target=prefix+'ui/apps/chat/src/lib/vendors/big-integer/LICENSE'
assert b'\r\n' in files[target], 'Expected exact upstream CRLF fixture'
def archive(destination,contents):
 with zipfile.ZipFile(destination,'w',zipfile.ZIP_DEFLATED) as z:
  for name,data in contents.items():z.writestr(name,data)
helpers={}
exec(compile((repo/'scripts/audit-packages.py').read_text().split('out=pathlib.Path(sys.argv[1])')[0],'audit-helpers','exec'),helpers)
with tempfile.TemporaryDirectory(prefix='localai-notice-audit-') as scratch:
 root=pathlib.Path(scratch);path=root/'notice-fixture.zip';archive(path,files)
 with zipfile.ZipFile(path) as z:assert helpers['verify_notice_manifests'](z,z.namelist())>=18
 changed=dict(files);changed[target]=changed[target].replace(b'\r\n',b'\n');archive(path,changed)
 try:
  with zipfile.ZipFile(path) as z:helpers['verify_notice_manifests'](z,z.namelist())
 except AssertionError as e:assert 'Notice integrity mismatch' in str(e),str(e)
 else:raise AssertionError('normalized license accepted')
 print('Synthetic notice ZIP fixtures: exact bytes accepted; normalized license rejected.')
