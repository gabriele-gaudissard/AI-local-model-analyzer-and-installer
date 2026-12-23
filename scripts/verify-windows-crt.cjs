// Inspect the actual running server: preinstalled host DLLs must not mask omissions.
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict'),{execFileSync}=require('node:child_process');
module.exports=function verifyWindowsCRT(root){
 if(process.platform!=='win32')return;
 const program=`$ErrorActionPreference='Stop'; $p=Get-CimInstance Win32_Process -Filter "Name='llama-server.exe'" | Where-Object { $_.ExecutablePath -and $_.ExecutablePath.StartsWith($env:LOCALAI_CRT_ROOT,[System.StringComparison]::OrdinalIgnoreCase) }; if(-not $p){throw 'Owned llama-server is missing'}; $r=@(); foreach($i in $p){ $r+= [pscustomobject]@{Server=$i.ExecutablePath;Modules=@((Get-Process -Id $i.ProcessId -ErrorAction Stop).Modules | ForEach-Object {$_.FileName})} }; ConvertTo-Json -Depth 4 -Compress -InputObject @($r)`;
 const rows=JSON.parse(execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',program],{encoding:'utf8',env:{...process.env,LOCALAI_CRT_ROOT:path.resolve(root),PSModulePath:path.join(process.env.SystemRoot,"System32","WindowsPowerShell","v1.0","Modules")}}));
 assert.ok(rows.length);
 const manifest=JSON.parse(fs.readFileSync(path.join(__dirname,'..','windows_crt.json'),'utf8'));
 for(const row of rows){
  const dir=path.dirname(row.Server),modules=new Map(row.Modules.map(p=>[path.basename(p).toLowerCase(),path.resolve(p).toLowerCase()]));
  for(const name of ['msvcp140.dll','vcruntime140.dll','vcruntime140_1.dll'])assert.equal(modules.get(name),path.join(dir,name).toLowerCase(),'Server loaded CRT outside its portable runtime: '+name);
  for(const f of manifest.Files){const data=fs.readFileSync(path.join(dir,f.Name));assert.equal(data.length,f.Size);assert.equal(require('node:crypto').createHash('sha256').update(data).digest('hex'),f.Hash)}
 }
 console.log('Actual Windows server loaded all three required Microsoft CRT libraries from its own runtime; all twelve app-local DLL hashes verified.');
};
