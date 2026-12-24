"""Exercise the actual publisher shell with a simulated GitHub draft/tag API.

No network, real release, credentials or application inference is used here.
The immutable source's real native/runtime/package gates remain mandatory.
"""
import hashlib,json,os,pathlib,subprocess,tempfile,textwrap

ROOT=pathlib.Path(__file__).resolve().parents[1]
workflow=(ROOT/'.github/workflows/publish-v46.yml').read_text()
section=workflow.split('      - name: Publish new assets without replacing a previous release\n',1)[1]
script=textwrap.dedent(section.split('        run: |\n',1)[1].split('\n  published-update-acceptance:',1)[0])
create='gh api -X POST "repos/$GITHUB_REPOSITORY/git/refs" -f "ref=refs/tags/$RELEASE_TAG" -f sha="$GITHUB_SHA"'
assert create in script
fake_gh=r'''#!/usr/bin/env python3
import json,os,pathlib,shutil,sys
p=pathlib.Path(os.environ['PUBLISH_STATE']);s=json.loads(p.read_text());a=sys.argv[1:]
def finish(code=0,value=None):
 p.write_text(json.dumps(s))
 if value is not None:print(value)
 sys.exit(code)
if a[:2]==['release','view']:finish(0 if s.get('release') else 1)
if a[:2]==['release','create']:
 assert not s.get('release') and '--draft' in a
 assert a[a.index('--target')+1]==os.environ['GITHUB_SHA']
 s.update(release=True,draft=True);finish()
if a[:2]==['release','download']:
 assert s.get('release')
 d=pathlib.Path(a[a.index('--dir')+1]);shutil.copytree('release-assets',d,dirs_exist_ok=True)
 if os.environ.get('CORRUPT_DOWNLOAD'): (d/'payload').write_bytes(b'damaged transfer')
 finish()
if a[:3]==['api','-X','POST']:
 assert a[3]=='repos/test/project/git/refs'
 assert 'ref=refs/tags/'+os.environ['RELEASE_TAG'] in a and not s.get('tag')
 s['tag']=next(x[4:] for x in a if x.startswith('sha='));finish()
if a[:2]==['release','edit']:
 assert s.get('draft') and s.get('tag')==os.environ['GITHUB_SHA']
 assert '--draft=false' in a and '--latest' in a
 s.update(draft=False,latest=os.environ['RELEASE_TAG']);finish()
if a[0]=='api':
 path=a[1]
 if path.endswith('/git/ref/tags/'+os.environ['RELEASE_TAG']):finish(0 if s.get('tag') else 1)
 if path.endswith('/commits/'+os.environ['RELEASE_TAG']):finish(0 if s.get('tag') else 1,s.get('tag'))
 if path.endswith('/branches/main'):finish(value=os.environ['GITHUB_SHA'])
 if path.endswith('/releases/latest'):finish(value=s.get('latest','v4.5'))
raise AssertionError(a)
'''
def run(body,initial=None,corrupt=False):
 with tempfile.TemporaryDirectory(prefix='localai-publish-test-') as name:
  d=pathlib.Path(name);(d/'bin').mkdir();gh=d/'bin/gh';gh.write_text(fake_gh);gh.chmod(0o700)
  assets=d/'release-assets';assets.mkdir();payload=b'public synthetic release fixture'
  (assets/'payload').write_bytes(payload)
  (assets/'SHA256SUMS.txt').write_text(hashlib.sha256(payload).hexdigest()+'  payload\n')
  state=d/'state.json';state.write_text(json.dumps(initial or {}))
  env=dict(os.environ,PATH=str(d/'bin')+os.pathsep+os.environ['PATH'],PUBLISH_STATE=str(state),GITHUB_REPOSITORY='test/project',GITHUB_SHA='a'*40,RELEASE_TAG='v4.6.1',RELEASE_VERSION='4.6.1',RELEASE_NOTES='docs/RELEASE-v4.6.1.md')
  if corrupt:env['CORRUPT_DOWNLOAD']='1'
  result=subprocess.run(['bash','-euo','pipefail','-c',body],cwd=d,env=env,capture_output=True,text=True,timeout=20)
  return result,json.loads(state.read_text())

result,state=run(script)
assert result.returncode==0,(result.stdout,result.stderr)
assert state=={'release':True,'draft':False,'tag':'a'*40,'latest':'v4.6.1'},state
# Reproduce the observed pre-fix failure: a verified draft still has no tag.
result,state=run(script.replace(create,''))
assert result.returncode!=0 and state=={'release':True,'draft':True},state
# Existing public releases and tags must never be replaced.
for initial in [{'release':True,'draft':False,'tag':'b'*40,'latest':'v4.5'},{'tag':'b'*40}]:
 result,state=run(script,initial)
 assert result.returncode!=0 and state==initial,(result.returncode,state)
# A damaged upload/download cannot create a tag or publish the draft.
result,state=run(script,corrupt=True)
assert result.returncode!=0 and state=={'release':True,'draft':True},state
print('Publisher shell: draft/tag lifecycle, old-defect reproduction, existing release/ref protection and corrupt-download refusal passed (simulated API).')
