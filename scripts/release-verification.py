"""Capture actual completed release gates, without declaring publication in advance."""
import hashlib,json,os,pathlib,urllib.request,zipfile
from release_context import load_release_context
context=load_release_context()
repo=os.environ['GITHUB_REPOSITORY'];run=os.environ['GITHUB_RUN_ID'];sha=os.environ['GITHUB_SHA'];jobs=[];page=1
while True:
 req=urllib.request.Request(f'https://api.github.com/repos/{repo}/actions/runs/{run}/jobs?per_page=100&page={page}',headers={'Authorization':'Bearer '+os.environ['GH_TOKEN'],'Accept':'application/vnd.github+json'})
 with urllib.request.urlopen(req) as r:items=json.load(r)['jobs']
 jobs.extend(items)
 if len(items)<100:break
 page+=1
checks=[j for j in jobs if j['name'] not in {'publish','published-update-acceptance'}]
assert len(checks)==21 and not any('(macos-15)' in j['name'] or 'macOS-Apple-Silicon' in j['name'] for j in checks)
assert checks and all(j['status']=='completed' and j['conclusion']=='success' for j in checks),[(j['name'],j['status'],j['conclusion']) for j in checks]
root=pathlib.Path('release-assets');screens=pathlib.Path('release-screenshots')
manifest=json.loads((root/'UPDATE-MANIFEST.json').read_text())
assert manifest['Version']==context['Version'] and manifest['UpdateProtocol']==context['UpdateProtocol'] and manifest['MemoryDeletionSchema']==context['MemoryDeletionSchema'] and manifest['Channel']=='stable' and set(manifest['Assets'])=={'windows-amd64','linux-amd64','linux-arm64','darwin-amd64'}
assert not any('Apple-Silicon' in p.name for p in root.iterdir())
actual=[p for p in screens.rglob('*.png') if 'real-screenshots' in p.parts or 'native' in str(p)]
assert len(actual)>=11, 'Expected actual browser and native Windows screenshots'
with zipfile.ZipFile(root/'UI-SCREENSHOTS.zip','w',zipfile.ZIP_DEFLATED) as z:
 for p in actual:z.write(p,str(p.relative_to(screens)))
 for p in screens.rglob('EVIDENCE.txt'):z.write(p,str(p.relative_to(screens)))
evidence={'SourceCommit':sha,'Version':context['Version'],'WorkflowRun':f'https://github.com/{repo}/actions/runs/{run}','Gates':[{'Name':j['name'],'Conclusion':j['conclusion'],'URL':j['html_url']} for j in checks],'PhysicalUSB':'not tested','PhysicalComputerTransfer':'not tested','DiscreteGPU':'not tested; see native runtime logs for any measured offload','Publication':'Assets are validated before draft upload. Published download byte/hash verification follows in this workflow; consult its final conclusion.'}
(root/'VERIFICATION.json').write_text(json.dumps(evidence,indent=2)+'\n')
def digest(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for b in iter(lambda:f.read(1024*1024),b''):h.update(b)
 return h.hexdigest()
(root/'SHA256SUMS.txt').write_text(''.join(digest(p)+'  '+p.name+'\n' for p in sorted(root.iterdir()) if p.is_file() and p.name!='SHA256SUMS.txt'))
