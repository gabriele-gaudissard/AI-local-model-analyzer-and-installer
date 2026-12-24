"""Exercise the auditor's actual platform-set validation independently of ZIP contents."""
import pathlib,tempfile
source=(pathlib.Path(__file__).parent/'audit-packages.py').read_text()
scope={};exec(compile(source.split('out=pathlib.Path(sys.argv[1])')[0],'audit-helpers','exec'),scope)
verify=scope['verify_archive_set']
labels={'windows-amd64':'Windows-x64','linux-amd64':'Linux-x64','linux-arm64':'Linux-arm64','darwin-amd64':'macOS-Intel','darwin-arm64':'macOS-Apple-Silicon'}
for channel in ['stable','development']:
 with tempfile.TemporaryDirectory() as name:
  out=pathlib.Path(name);platforms=set(labels)-({'darwin-arm64'} if channel=='stable' else set())
  manifest={'Channel':channel,'Version':'4.6.0','Assets':dict.fromkeys(platforms,{})}
  for file in ['LocalAI-v4.6.0-source.zip','THIRD-PARTY-NOTICES.zip']+[prefix+labels[k]+'.zip' for k in platforms for prefix in ['LocalAI-Portable-','LocalAI-Portable-Bootstrap-']]: (out/file).touch()
  verify(out,manifest)
  missing=out/'LocalAI-Portable-Windows-x64.zip';missing.unlink()
  try:verify(out,manifest)
  except AssertionError:pass
  else:raise AssertionError('missing archive accepted')
  missing.touch()
  (out/'unexpected.zip').touch()
  try:verify(out,manifest)
  except AssertionError:pass
  else:raise AssertionError('unexpected archive accepted')
print('Stable/development archive sets: complete accepted, missing and unexpected rejected.')
