"""Validate versioned release metadata before building or publishing immutable assets."""
import argparse,json,pathlib,re

def load_release_context(root=None):
 root=pathlib.Path(root or pathlib.Path(__file__).resolve().parents[1]).resolve()
 config=json.loads((root/'release-config.json').read_text())
 assert config['Schema']==1 and config['Channel']=='stable', 'Unsupported release metadata'
 version=config['Version'];assert re.fullmatch(r'[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}',version), 'Invalid release version'
 assert config['Tag']=='v'+version, 'Release tag/version mismatch'
 match=re.search(r'var\s+appVersion\s*=\s*"([^"]+)"',(root/'updater.go').read_text())
 assert match and match[1]==version, 'Executable/release version mismatch'
 assert set(config['ApprovedPlatforms'])=={'windows-amd64','linux-amd64','linux-arm64','darwin-amd64'}, 'Unapproved stable platform scope'
 assert len(config['ApprovedPlatforms'])==4, 'Duplicate platform'
 assert config['UpdateProtocol']==1 and config['MemorySchema']==4 and config['MemoryDeletionSchema']==2 and config['ConversationSchema']==1 and config['ConfigSchema']==1, 'Unsupported release schemas/protocol'
 assert config['NotesFile']=='docs/RELEASE-v'+version+'.md', 'Invalid release notes path'
 assert (root/config['NotesFile']).is_file(), 'Release notes missing'
 return config

if __name__=='__main__':
 parser=argparse.ArgumentParser();parser.add_argument('--field',choices=['Version','Tag','NotesFile']);parser.add_argument('--github-output',action='store_true');args=parser.parse_args()
 config=load_release_context()
 if args.github_output:
  for key,field in [('version','Version'),('tag','Tag'),('notes','NotesFile')]:print(key+'='+config[field])
 elif args.field:print(config[args.field])
 else:print(json.dumps(config,indent=2))
