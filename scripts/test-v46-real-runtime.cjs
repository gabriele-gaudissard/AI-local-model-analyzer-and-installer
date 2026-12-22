const {spawn}=require('node:child_process');
const assert=require('node:assert/strict');const fs=require('node:fs');const path=require('node:path');
const root=path.resolve(process.argv[2]);const binary=path.join(root,'launchers','linux-amd64','LocalAI-Portable');
fs.mkdirSync(path.join(root,'data'),{recursive:true});fs.writeFileSync(path.join(root,'data','backend.txt'),'ollama');const children=[];let lastEndpoint='';
const wait=ms=>new Promise(r=>setTimeout(r,ms));
async function launch(bin,mode){const c=spawn(bin,['--no-browser',mode],{stdio:['ignore','pipe','inherit']});children.push(c);const url=await new Promise((ok,fail)=>{let b='';let timer=setTimeout(()=>fail(Error('No application URL')),20000);c.stdout.on('data',x=>{b+=x;let m=b.match(/http:\/\/127\.0\.0\.1:\d+\/(?:\?chat=1)?#\w{64}/);if(m){clearTimeout(timer);ok(m[0])}});c.once('error',fail)});return {c,url}}
async function api(url,route,body={}){const u=new URL(url);let r=await fetch(u.origin+'/api/'+route,{method:'POST',headers:{'Content-Type':'application/json','X-LocalAI-Token':u.hash.slice(1)},body:JSON.stringify(body)});if(!r.ok)throw Error(route+' '+await r.text());return r.json()}
async function engine(url,route,body){let r=await fetch(url+route,{method:body?'POST':'GET',headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});if(!r.ok)throw Error(route+' '+await r.text());return r.json()}
async function quit(app){await api(app.url,'quit');for(let i=0;i<60&&app.c.exitCode===null;i++)await wait(250);assert.notEqual(app.c.exitCode,null)}
(async()=>{try{
 const a=await launch(binary,'--advisor'),chat=await launch(binary,'--chat');await api(a.url,'heartbeat',{Tab:'aaaaaaaaaaaaaaaa'});await api(chat.url,'heartbeat',{Tab:'bbbbbbbbbbbbbbbb'});
 const tick=setInterval(()=>{api(a.url,'heartbeat',{Tab:'aaaaaaaaaaaaaaaa'}).catch(()=>{});api(chat.url,'heartbeat',{Tab:'bbbbbbbbbbbbbbbb'}).catch(()=>{})},5000);
 try{
 await api(a.url,'models');await api(chat.url,'models');const x=await api(a.url,'system'),y=await api(chat.url,'system');assert.equal(x.api,y.api);assert.notEqual(x.api,'http://127.0.0.1:11434/v1');lastEndpoint=x.api.replace(/\/v1$/,'');assert.ok(x.engine);
 const model='smollm2:135m';await engine(lastEndpoint,'/api/pull',{model,stream:false});const tags=await engine(lastEndpoint,'/api/tags');assert.ok(tags.models.some(m=>m.name===model));
 await api(chat.url,'model/select',{Name:model});const answer=await engine(lastEndpoint,'/api/chat',{model,messages:[{role:'user',content:'Reply with the word hello.'}],stream:false,options:{num_gpu:0,num_predict:16}});assert.ok(answer.message.content);
 assert.ok(fs.existsSync(path.join(root,'models','manifests')));await quit(a);assert.ok((await engine(lastEndpoint,'/api/version')).version);await quit(chat);
 for(let i=0;i<40;i++){try{await engine(lastEndpoint,'/api/version')}catch{lastEndpoint='';break}await wait(500)}assert.equal(lastEndpoint,'','broker engine did not exit');
 }finally{clearInterval(tick)}
 const moved=root+' moved-é';fs.renameSync(root,moved);const movedBinary=path.join(moved,'launchers','linux-amd64','LocalAI-Portable');const b=await launch(movedBinary,'--chat');await api(b.url,'heartbeat',{Tab:'cccccccccccccccc'});const rows=await api(b.url,'models');assert.ok(rows.models.some(m=>m.Name==='smollm2:135m'));await quit(b);console.log('Real Ollama: isolated endpoint, shared runtime, model pull, generation, shutdown and directory relocation passed.');
}finally{for(const c of children)if(c.exitCode===null)c.kill()}})().catch(e=>{console.error(e);process.exitCode=1});
