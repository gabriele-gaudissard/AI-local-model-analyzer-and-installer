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
with tempfile.TemporaryDirectory(prefix='localai-notice-audit-') as scratch:
 root=pathlib.Path(scratch)
 for i in range(11):archive(root/f'fixture-{i}.zip',files)
 command=[sys.executable,str(repo/'scripts/audit-packages.py'),str(root)]
 valid=subprocess.run(command,capture_output=True,text=True)
 assert valid.returncode==0,valid.stderr
 changed=dict(files);changed[target]=changed[target].replace(b'\r\n',b'\n')
 archive(root/'fixture-0.zip',changed)
 invalid=subprocess.run(command,capture_output=True,text=True)
 assert invalid.returncode!=0 and 'Notice integrity mismatch' in invalid.stderr,invalid.stdout+invalid.stderr
 print('Synthetic notice ZIP fixtures: exact bytes accepted; normalized license rejected.')
