"""Synthetic metadata fixtures; no release or network operation is performed."""
import copy,json,pathlib,tempfile
from release_context import load_release_context

source=pathlib.Path(__file__).resolve().parents[1]
config=load_release_context(source)
with tempfile.TemporaryDirectory(prefix='localai-release-context-') as name:
 root=pathlib.Path(name);(root/'docs').mkdir();(root/'updater.go').write_text('var appVersion="'+config['Version']+'"')
 (root/config['NotesFile']).write_text('Synthetic release notes fixture')
 for change in [{},{'Tag':'v0.0.0'},{'Version':'4.6.1;exit 0'},{'ApprovedPlatforms':config['ApprovedPlatforms']+['darwin-arm64']},{'NotesFile':'../outside.md'},{'MemoryDeletionSchema':3},{'Channel':'development'}]:
  candidate=copy.deepcopy(config);candidate.update(change);(root/'release-config.json').write_text(json.dumps(candidate))
  if not change:assert load_release_context(root)==config;continue
  try:load_release_context(root)
  except AssertionError:pass
  else:raise AssertionError('Unsafe release metadata accepted: '+repr(change))
print('Release context: matching metadata accepted; tag/version, shell text, platform, notes and schema/channel mismatches rejected.')
