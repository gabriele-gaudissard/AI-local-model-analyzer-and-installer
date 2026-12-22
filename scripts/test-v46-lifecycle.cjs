const {spawn}=require('node:child_process');
const fs=require('node:fs');const os=require('node:os');const path=require('node:path');
const assert=require('node:assert/strict');
const binary=path.resolve(process.argv[2]);
const root=fs.mkdtempSync(path.join(os.tmpdir(),'localai-session-'));
const env={...process.env,LOCALAPPDATA:root,HOME:root,XDG_DATA_HOME:path.join(root,'data')};
const children=[];
async function launch(...args){
 const c=spawn(binary,['--no-browser',...args],{env,stdio:['ignore','pipe','inherit']});children.push(c);
 const url=await new Promise((ok,fail)=>{let buf='';const timer=setTimeout(()=>fail(Error('No application URL')),20000);c.stdout.on('data',x=>{buf+=x;let m=buf.match(/http:\/\/127\.0\.0\.1:\d+\/(?:\?chat=1)?#\w{64}/);if(m){clearTimeout(timer);ok(m[0])}});c.once('error',fail);c.once('exit',code=>{clearTimeout(timer);fail(Error('Premature exit '+code))})});return {c,url};
}
async function api(url,route,body={}){
 const u=new URL(url),r=await fetch(u.origin+'/api/'+route,{method:'POST',headers:{'Content-Type':'application/json','X-LocalAI-Token':u.hash.slice(1)},body:JSON.stringify(body)});if(!r.ok)throw Error(route+' '+await r.text());return r.json();
}
const wait=ms=>new Promise(r=>setTimeout(r,ms));
async function closed(c){for(let i=0;i<80&&c.exitCode===null;i++)await wait(250);assert.notEqual(c.exitCode,null,'application process still running')}
(async()=>{try{
 const a=await launch('--advisor'),a2=await launch('--advisor');assert.equal(a.url,a2.url);await closed(a2.c);
 const chat=await launch('--chat');assert.notEqual(new URL(chat.url).origin,new URL(a.url).origin);
 const tab='aaaaaaaaaaaaaaaa',tab2='bbbbbbbbbbbbbbbb';
 await api(a.url,'heartbeat',{Tab:tab});await api(a.url,'heartbeat',{Tab:tab2});await api(a.url,'heartbeat',{Tab:tab,Closed:true});await wait(1000);assert.equal(a.c.exitCode,null);
 await api(a.url,'heartbeat',{Tab:tab2,Closed:true});await wait(500);await api(a.url,'heartbeat',{Tab:tab});await wait(500);assert.equal(a.c.exitCode,null);
 await api(a.url,'heartbeat',{Tab:tab,Closed:true});await closed(a.c);
 await assert.rejects(api(a.url,'instance'));
 await api(chat.url,'quit');await closed(chat.c);
 console.log('Passed: duplicate launch, independent roles, tab leases, simulated refresh, final-tab process shutdown, port release.');
}finally{for(const c of children)if(c.exitCode===null)c.kill();fs.rmSync(root,{recursive:true,force:true})}})().catch(e=>{console.error(e);process.exitCode=1});
