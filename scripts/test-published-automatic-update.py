"""Real published update acceptance. Synthetic storage/predecessor are identified."""
import argparse,hashlib,json,os,pathlib,shutil,signal,subprocess,tempfile,time,urllib.request,zipfile

p=argparse.ArgumentParser();p.add_argument('--assets',required=True);p.add_argument('--version',required=True);p.add_argument('--tag',required=True);p.add_argument('--out',required=True);a=p.parse_args()
assets=pathlib.Path(a.assets).resolve();out=pathlib.Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
manifest=json.loads((assets/'UPDATE-MANIFEST.json').read_text());source_sha=os.environ['GITHUB_SHA']
assert manifest['Version']==a.version and manifest['SourceCommit']==source_sha and manifest['Channel']=='stable' and manifest['UpdateProtocol']==1
def digest(path):
 with path.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
advertised={}
for line in (assets/'SHA256SUMS.txt').read_text().splitlines():
 h,name=line.split();assert name==pathlib.Path(name).name and name not in advertised
 assert digest(assets/name)==h,(name,'Published checksum mismatch');advertised[name]=h
assert set(advertised)=={p.name for p in assets.iterdir() if p.is_file() and p.name!='SHA256SUMS.txt'}
source=assets/('LocalAI-v'+a.version+'-source.zip')
tracked={}
for line in subprocess.check_output(['git','ls-tree','-r','HEAD'],text=True).splitlines():
 metadata,name=line.split('\t',1);mode,kind,sha=metadata.split()
 # The source package intentionally omits historical downloadable binaries,
 # exactly as scripts/package-v46.py does. All application/source blobs remain verified.
 if kind=='blob' and not name.startswith('downloads/'):tracked[name]=sha
with zipfile.ZipFile(source) as z:
 assert len(z.namelist())==len(set(z.namelist())) and set(z.namelist())==set(tracked),'Source archive differs from released tree'
 for name,sha in tracked.items():
  b=z.read(name);assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==sha,name
for asset in manifest['Assets'].values():
 path=assets/asset['Asset'];assert path.stat().st_size==asset['Size'] and digest(path)==asset['Hash']
 metadata=subprocess.check_output(['go','version','-m',str(path)],text=True)
 assert 'vcs.revision='+source_sha in metadata and 'vcs.modified=false' in metadata,asset['Asset']
scratch=pathlib.Path(tempfile.mkdtemp(prefix='published-updater-'))
children=[];logs=[];roles=set();next_heartbeat=0
def api(role,route,body=None):
 session=json.loads((data/'sessions'/(role+'.json')).read_text())
 req=urllib.request.Request(session['URL']+'api/'+route,data=json.dumps(body or {}).encode(),headers={'Content-Type':'application/json','X-LocalAI-Token':session['Token']},method='POST')
 with urllib.request.urlopen(req,timeout=10) as r:
  v=json.load(r);assert 'error' not in v,v;return v
def wait_for(test,seconds=40):
 global next_heartbeat
 deadline=time.monotonic()+seconds
 while time.monotonic()<deadline:
  if time.monotonic()>next_heartbeat:
   for role in list(roles):
    try:api(role,'heartbeat',{'Tab':'aaaaaaaaaaaaaaaa'})
    except (OSError,ValueError,KeyError,AssertionError):pass
   next_heartbeat=time.monotonic()+5
  try:
   value=test()
   if value:return value
  except (OSError,ValueError,KeyError,AssertionError):pass
  time.sleep(0.1)
 raise AssertionError('Published update acceptance wait timed out')
def launch(target,args):
 log=(scratch/('process-'+str(len(children))+'.log')).open('wb');logs.append(log)
 c=subprocess.Popen([str(target),*args],env=env,stdout=log,stderr=log,start_new_session=True);children.append(c);return c
def quit_role(role):
 api(role,'quit',{'CancelActive':True});roles.discard(role);wait_for(lambda:not(data/'sessions'/(role+'.json')).exists())
def fixture(name):
 global data,env
 host=scratch/name;data=host/'LocalAI-Universal';data.mkdir(parents=True)
 stub=host/'bin';stub.mkdir();(stub/'xdg-open').write_text('#!/bin/sh\nexit 0\n');(stub/'xdg-open').chmod(0o700)
 env=dict(os.environ,LOCALAPPDATA=str(host),HOME=str(host/'home'),XDG_CONFIG_HOME=str(host/'home/.config'),PATH=str(stub)+os.pathsep+os.environ['PATH'],BROWSER='/bin/true')
 config={'model':'legacy:latest','use':'daily','priority':'quality','options':{'num_ctx':8192,'num_predict':2048,'temperature':0.4,'num_thread':3,'num_gpu':0}}
 history={'ID':'a'*32,'Title':'Published-channel fixture','Model':'legacy:latest','Messages':[{'role':'user','content':'Synthetic history to preserve.'}],'Updated':'2026-01-01T00:00:00Z'}
 protected={data/'config.json':json.dumps(config).encode(),data/'profiles'/(hashlib.sha256(b'legacy:latest').hexdigest()+'.json'):json.dumps(config).encode(),data/'history'/('a'*32+'.json'):json.dumps(history).encode(),data/'language.txt':b'it',data/'backend.txt':b'ollama',data/'gguf'/'existing-model.sentinel':b'Model-storage sentinel, not weights or inference evidence.'}
 for path,b in protected.items():path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(b)
 return protected,{str(path.relative_to(host)):digest(path) for path in protected},host
def assert_preserved(protected,before,host):
 assert {str(path.relative_to(host)):digest(path) for path in protected}==before,'Existing data bytes changed'
result={'Version':a.version,'ReleasedSource':source_sha,'Tag':a.tag,'PublishedFiles':{p.name:digest(p) for p in assets.iterdir() if p.is_file()},'SourceGitBlobs':len(tracked),'PhysicalGPUUSB':'Not tested by this native Linux update acceptance'}
try:
 # Actual original published v4.6 updater, with its documented legacy entry point.
 protected,before,host=fixture('actual previous version PC-é');env['GITHUB_ACTIONS']='true'
 previous=host/'Analyzer';old_record=json.loads(pathlib.Path('docs/V46-PUBLISHED-VERIFICATION.json').read_text())
 old_hash=next(x['SHA256'] for x in old_record['PublishedFilesDownloadedAndVerified'] if x['Name']=='LocalAI-Linux-x64')
 urllib.request.urlretrieve('https://github.com/'+os.environ['GITHUB_REPOSITORY']+'/releases/download/v4.6/LocalAI-Linux-x64',previous)
 assert digest(previous)==old_hash;previous.chmod(0o700)
 stage=host/'.localai-update-published';stage.mkdir();shutil.copy2(previous,stage/'updater');shutil.copy2(assets/'LocalAI-Linux-x64',stage/'new')
 (stage/'new').chmod(0o700) # Raw release downloads do not carry Unix executable bits.
 expected=manifest['Assets']['linux-amd64']['Hash']
 (stage/'request.json').write_text(json.dumps({'Target':str(previous),'OldHash':old_hash,'NewHash':expected,'Version':a.tag,'Size':(stage/'new').stat().st_size,'Chat':True}))
 c=launch(stage/'updater',['--apply-update']);assert c.wait(timeout=30)==0
 roles.add('chat');wait_for(lambda:api('chat','instance').get('ok'))
 assert digest(previous)==expected and digest(stage/'previous')==old_hash
 assert api('chat','update/settings')['InstalledVersion']==a.version
 assert_preserved(protected,before,host);quit_role('chat')
 result['ActualHistoricalUpgrade']='Verified published v4.6 helper -> published current executable; old backup, live version, existing synthetic data and controlled shutdown verified'
 # New coordinator source with an explicit old version is a predecessor fixture.
 extracted=scratch/'source';extracted.mkdir()
 with zipfile.ZipFile(source) as z:z.extractall(extracted)
 protected,before,host=fixture('automatic predecessor PC-é');env['GITHUB_ACTIONS']='false'
 analyzer=host/'Analyzer';chat=data/'LocalAI-Chat'
 subprocess.run(['go','build','-buildvcs=false','-ldflags','-X main.edition=universal -X main.appVersion=4.6.0 -X main.buildCommit='+source_sha,'-o',str(analyzer),'.'],cwd=extracted,check=True)
 shutil.copy2(analyzer,chat);old_hash=digest(analyzer);(data/'analyzer-path.txt').write_text(str(analyzer))
 launch(analyzer,['--web-advisor']);roles.add('analyzer');wait_for(lambda:api('analyzer','instance').get('ok'))
 launch(chat,['--chat']);roles.add('chat');wait_for(lambda:api('chat','instance').get('ok'))
 state_dir=data/'automatic-updates/linux-amd64'
 state=wait_for(lambda:(lambda x:x if x.get('Phase')=='prepared-restart-required' else None)(json.loads((state_dir/'check.json').read_text())),240)
 assert state['AvailableVersion'].removeprefix('v')==a.version and (state_dir/'current.json').read_text()==expected
 assert digest(state_dir/expected/'candidate')==expected and len(list(state_dir.glob('*/candidate')))==1
 assert digest(analyzer)==old_hash and digest(chat)==old_hash
 quit_role('analyzer');launch(analyzer,['--web-advisor']);roles.add('analyzer');wait_for(lambda:api('analyzer','instance').get('ok'))
 assert digest(analyzer)==old_hash and api('chat','instance').get('ok'),'Live peer was replaced/interrupted'
 quit_role('analyzer');quit_role('chat');launch(chat,['--chat']);roles.add('chat')
 wait_for(lambda:digest(analyzer)==expected and digest(chat)==expected,60)
 wait_for(lambda:api('chat','update/settings').get('InstalledVersion')==a.version,60)
 transaction=json.loads((state_dir/expected/'standard-state.json').read_text());assert transaction['Phase']=='committed'
 assert not(state_dir/'standard-active.json').exists() and not(state_dir/'current.json').exists()
 assert_preserved(protected,before,host);assert json.loads(pathlib.Path(str(chat)+'.version').read_text())['Version']==a.version
 settings=api('chat','update/settings');assert settings['Policy']['Enabled'] and settings['Policy']['Download']
 settings['Policy']['Enabled']=False;api('chat','update/settings',{'Policy':settings['Policy']});quit_role('chat')
 assert not json.loads((data/'automatic-updates.json').read_text())['Enabled']
 result['AutomaticPublishedChannel']={'Predecessor':'Released coordinator source with explicit 4.6.0 version override; synthetic predecessor, not historical v4.6 code','Transport':'Production GitHub stable metadata/checksum/manifest and application download; no mocked transport','DownloadedSHA256':expected,'PairedReplacement':True,'LivePeerDeferred':True,'PreparedCopies':1,'InstalledVersionVerifiedByLiveAPI':True,'ExplicitDisablePreserved':True,'Preservation':'Synthetic history/profile/config/language/backend and model-storage sentinel','Lifecycle':'Real processes and controlled shutdown; synthetic tab heartbeats, not browser/GPU/physical USB acceptance'}
 (out/'VERIFICATION.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
finally:
 for role in list(roles):
  try:api(role,'quit',{'CancelActive':True})
  except Exception:pass
 for c in children:
  try:os.killpg(c.pid,signal.SIGTERM)
  except ProcessLookupError:pass
 for log in logs:log.close()
