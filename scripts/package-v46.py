#!/usr/bin/env python3
"""Build distributable packages from explicit CI binaries and verified runtime assets.
No local settings, memories, conversations or models are read or included.
"""
import argparse,hashlib,json,os,pathlib,shutil,subprocess,tarfile,urllib.request,zipfile
p=argparse.ArgumentParser();p.add_argument('--binaries',required=True);p.add_argument('--out',required=True);p.add_argument('--version',required=True);p.add_argument('--stable-only',action='store_true');a=p.parse_args()
out=pathlib.Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
binaries=pathlib.Path(a.binaries).resolve();source=pathlib.Path(__file__).resolve().parents[1]
variants={
'windows-amd64':('Windows-x64','llama-b13636-bin-win-cpu-x64.zip','f122215cc06a086f33354a53eac7333744278b7aa9c1c77191c4447d29483af4',27765259),
'linux-amd64':('Linux-x64','llama-b13636-bin-ubuntu-x64.tar.gz','7937daae920a2a00ad0d313b2e4c1d8f9679453b7a89c507f7c93990293ac9a0',24813288),
'linux-arm64':('Linux-arm64','llama-b13636-bin-ubuntu-arm64.tar.gz','7c914ecdb6b2a30f4dc9659911f83327db3711319d96892af699e6b804c47f1c',20244738),
'darwin-amd64':('macOS-Intel','llama-b13170-bin-macos-x64.tar.gz','4cf88a6ee9c217901d6e7c574f6299acb85839a81bb8ea35678387f8bae35ddb',12864531),
'darwin-arm64':('macOS-Apple-Silicon','llama-b13636-bin-macos-arm64.tar.gz','a594ef242938f86ce41a4bab8c958d1a3256e3db94d207e63050c40370c064b4',17904741)
}
if a.stable_only:variants.pop('darwin-arm64')
def digest(path):
 h=hashlib.sha256()
 with open(path,'rb') as f:
  for b in iter(lambda:f.read(1024*1024),b''):h.update(b)
 return h.hexdigest()
def zipped(root,path):
 with zipfile.ZipFile(path,'w',zipfile.ZIP_DEFLATED) as z:
  for d in sorted(root.rglob('*')):
   if d.is_dir():
    info=zipfile.ZipInfo(str(d.relative_to(root.parent))+'/');info.external_attr=(0o40755<<16)|0x10|(2 if d.name=='.local-ai' else 0);z.writestr(info,b'')
  for f in sorted(root.rglob('*')):
   if f.is_file():z.write(f,str(f.relative_to(root.parent)))
cache=out/'runtime-cache';cache.mkdir(exist_ok=True)
import importlib.util
_crt_spec=importlib.util.spec_from_file_location('windows_crt',source/'scripts/windows-crt.py')
_crt=importlib.util.module_from_spec(_crt_spec);_crt_spec.loader.exec_module(_crt)
windows_crt_files=_crt.prepare(cache)
manifest={'Version':a.version,'SourceCommit':os.environ.get('GITHUB_SHA','development'),'MemorySchema':4,'MemoryDeletionSchema':2,'UpdateProtocol':1,'ConversationSchema':1,'ConfigSchema':1,'Channel':'stable' if a.stable_only else 'development','Assets':{}}
staging=out/'package-staging';staging.mkdir(exist_ok=True)
for platform,(label,asset,hash_,size) in variants.items():
 binary=binaries/('LocalAI-'+platform)
 if not binary.is_file():raise RuntimeError('Missing built binary: '+str(binary))
 suffix='.exe' if platform.startswith('windows') else ''
 standard='LocalAI-'+label+suffix;shutil.copy2(binary,out/standard);os.chmod(out/standard,0o755)
 manifest['Assets'][platform]={'Asset':standard,'Hash':digest(out/standard),'Size':(out/standard).stat().st_size}
 version=asset.split('-')[1]
 archive=cache/asset
 if not archive.is_file() or digest(archive)!=hash_:
  urllib.request.urlretrieve('https://github.com/ggml-org/llama.cpp/releases/download/'+version+'/'+asset,archive)
 if archive.stat().st_size!=size or digest(archive)!=hash_:raise RuntimeError('Runtime integrity failed: '+asset)
 root=staging/('LocalAI-Portable-'+label)
 if root.exists():shutil.rmtree(root)
 exe=root/'launchers'/platform/('LocalAI-Portable'+suffix);exe.parent.mkdir(parents=True)
 shutil.copy2(binary,exe);os.chmod(exe,0o755)
 runtime=root/'data'/'runtime'/'llama.cpp'/platform/(version+'-cpu');runtime.mkdir(parents=True)
 if asset.endswith('.zip'):
  with zipfile.ZipFile(archive) as z:
   for info in z.infolist():
    target=(runtime/info.filename).resolve()
    if not target.is_relative_to(runtime.resolve()):raise RuntimeError('Unsafe archive path')
   z.extractall(runtime)
 else:
  with tarfile.open(archive) as t:t.extractall(runtime,filter='data')
 server=next(runtime.rglob('llama-server'+suffix))
 if platform=='windows-amd64':
  for name,data in windows_crt_files.items():(server.parent/name).write_bytes(data)
 for f in runtime.rglob('*'):
  if f.is_file():os.chmod(f,0o755)
 (runtime/'verified.json').write_text(json.dumps(str(server.relative_to(runtime))),encoding='utf-8')
 extras={
 'windows-amd64':('vulkan','llama-b13636-bin-win-vulkan-x64.zip','53b2798a10f5a336992037d8801986596dfb0050c068c7cfff16e9ee789596eb',31155240),
 'linux-amd64':('vulkan','llama-b13636-bin-ubuntu-vulkan-x64.tar.gz','3bf050c0099229be0faef2627cf56e345a7c101e05122d2d0cc6abb7c1c19b7c',29495405),
 'linux-arm64':('vulkan','llama-b13636-bin-ubuntu-vulkan-arm64.tar.gz','600d60ae26529885c207fda6146c8db98d0602ef1191fbedf8343d926e3bcd52',24923981),
 'darwin-arm64':('metal',asset,hash_,size)}
 mode,gpu_asset,gpu_hash,gpu_size=extras.get(platform,('cpu',asset,hash_,size));gpu_archive=cache/gpu_asset
 if not gpu_archive.is_file() or digest(gpu_archive)!=gpu_hash:urllib.request.urlretrieve('https://github.com/ggml-org/llama.cpp/releases/download/'+version+'/'+gpu_asset,gpu_archive)
 if gpu_archive.stat().st_size!=gpu_size or digest(gpu_archive)!=gpu_hash:raise RuntimeError('GPU runtime integrity failed')
 gpu=root/'data'/'runtime'/'llama.cpp'/platform/(version+'-'+mode);gpu.mkdir(parents=True,exist_ok=True)
 if gpu_asset.endswith('.zip'):
  with zipfile.ZipFile(gpu_archive) as z:
   for info in z.infolist():
    if not (gpu/info.filename).resolve().is_relative_to(gpu.resolve()):raise RuntimeError('Unsafe GPU archive')
   z.extractall(gpu)
 else:
  with tarfile.open(gpu_archive) as t:t.extractall(gpu,filter='data')
 gpu_server=next(gpu.rglob('llama-server'+suffix))
 if platform=='windows-amd64':
  for name,data in windows_crt_files.items():(gpu_server.parent/name).write_bytes(data)
 for f in gpu.rglob('*'):
  if f.is_file():os.chmod(f,0o755)
 (gpu/'verified.json').write_text(json.dumps(str(gpu_server.relative_to(gpu))),encoding='utf-8')

 for name in ['settings','profiles','memory','history','preferences','recommended']:(root/'data'/name).mkdir(exist_ok=True)
 for name in ['cache','temp','logs','backups','licenses']:(root/name).mkdir(exist_ok=True)
 (root/'RELEASE.json').write_text(json.dumps({'ApplicationVersion':a.version,'SourceCommit':os.environ.get('GITHUB_SHA','development'),'RuntimeVersion':version,'Platform':platform}),encoding='utf-8')
 (root/'localai-portable.json').write_text(json.dumps({'Schema':1,'ID':'template'}),encoding='utf-8')
 (root/'data'/'backend.txt').write_text('llama.cpp')
 (root/'data'/'language.txt').write_text('en')
 # Use CPU bundle until the user explicitly prepares another variant.
 (root/'data'/'acceleration.txt').write_text('auto')
 for f in (source/'licenses').rglob('*'):
  if f.is_file():
   dest=root/'licenses'/f.relative_to(source/'licenses');dest.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(f,dest)
 (root/'licenses'/'RUNTIME-SOURCE.txt').write_text('Official llama.cpp '+version+': '+asset+'\nSHA-256: '+hash_+'\nPublisher signature not asserted.\n')
 if suffix:
  for role,name in [('advisor','Analyzer'),('chat','Chat')]:
   (root/(name+'.cmd')).write_text('@echo off\n"%~dp0launchers\\'+platform+'\\LocalAI-Portable.exe" --'+role+'\n')
 else:
  for role,name in [('advisor','Analyzer'),('chat','Chat')]:
   launcher=root/(name+('.command' if platform.startswith('darwin') else '.sh'))
   launcher.write_text('#!/bin/sh\ncd -- "$(dirname -- "$0")" || exit 1\nexec "./launchers/'+platform+'/LocalAI-Portable" --'+role+'\n');os.chmod(launcher,0o755)
 (root/'README.txt').write_text('Portable Mode is experimental. Read and accept the first-launch notice before activation. Runtime included; model weights are not included. Prepare a compatible model before offline chat. Memories and history are plaintext. Exit the application, then use operating-system safe removal.\n')
 hidden=root/'.local-ai';hidden.mkdir()
 for child in list(root.iterdir()):
  if child!=hidden:shutil.move(str(child),str(hidden/child.name))
 payload=hidden/'launchers'/platform/('LocalAI-Portable'+suffix)
 for target in [root/('Local AI Universal'+suffix),hidden/('Restore Launcher'+suffix)]:shutil.copy2(payload,target);os.chmod(target,0o755)
 (hidden/'layout.json').write_text(json.dumps({'Schema':1,'InstallationID':'template','Platforms':{platform:{'Path':str(payload.relative_to(hidden)).replace(os.sep,'/'),'Hash':digest(payload),'Version':a.version,'Size':payload.stat().st_size}}},indent=2)+'\n')
 docs=hidden/'docs';docs.mkdir(exist_ok=True)
 recovery=json.loads((source/'extra_ui_locales.json').read_text(encoding='utf-8'))['Show hidden files to open .local-ai and run Restore Launcher. Keep backups of the internal folder.']
 text='Restore Launcher\n\n'+'\n'.join(language+': '+message for language,message in recovery.items())+'\n\nWindows: File Explorer > View > Show > Hidden items. macOS: Command+Shift+period. Linux: Ctrl+H (file manager dependent).\n'
 (docs/'RESTORE-LAUNCHER.txt').write_text(text,encoding='utf-8')
 shutil.copy2(source/'docs'/'PORTABLE-LAUNCHER.md',docs/'PORTABLE-LAUNCHER.md')
 shutil.copy2(source/'docs'/'GUIDA-ITALIANO.md',docs/'GUIDA-ITALIANO.md')
 zipped(root,out/('LocalAI-Portable-'+label+'.zip'))
 boot=staging/('LocalAI-Portable-Bootstrap-'+label);boot.mkdir(exist_ok=True)
 shutil.copy2(binary,boot/('LocalAI-Portable-Bootstrap'+suffix));os.chmod(boot/('LocalAI-Portable-Bootstrap'+suffix),0o755)
 (boot/'README.txt').write_text('This bootstrap requires Internet and writes its working settings beside the launcher, not to host AppData. Accept the experimental notice, choose a destination, then prepare the portable installation.\n')
 zipped(boot,out/('LocalAI-Portable-Bootstrap-'+label+'.zip'))
(out/'UPDATE-MANIFEST.json').write_text(json.dumps(manifest,indent=2)+'\n')
# Git-tracked source only: do not package the execution workspace or generated data.
tracked=subprocess.check_output(['git','ls-files','-z'],cwd=source).decode().split('\0')
with zipfile.ZipFile(out/('LocalAI-v'+a.version+'-source.zip'),'w',zipfile.ZIP_DEFLATED) as z:
 for name in tracked:
  if name and not name.startswith('downloads/') and (source/name).is_file():z.write(source/name,name)
# Common notices accompany raw Standard binaries and bootstrap packages too.
with zipfile.ZipFile(out/'THIRD-PARTY-NOTICES.zip','w',zipfile.ZIP_DEFLATED) as z:
 for f in sorted((source/'licenses').rglob('*')):
  if f.is_file():z.write(f,str(f.relative_to(source)))
 z.write(source/'THIRD-PARTY-NOTICES.md','THIRD-PARTY-NOTICES.md')
assets=[f for f in out.iterdir() if f.is_file() and f.name!='SHA256SUMS.txt']
(out/'SHA256SUMS.txt').write_text(''.join(digest(f)+'  '+f.name+'\n' for f in sorted(assets)))
print('Packaged explicit application/runtime assets without user data.')
