const {spawn}=require('node:child_process');
const fs=require('node:fs');const os=require('node:os');const path=require('node:path');const http=require('node:http');
const {chromium}=require('playwright');
const [binary,out]=process.argv.slice(2);
(async()=>{
 const root=fs.mkdtempSync(path.join(os.tmpdir(),'localai-suite-'));
 const appdir=path.join(root,'LocalAI-Universal');fs.mkdirSync(appdir,{recursive:true});
 fs.writeFileSync(path.join(appdir,'config.json'),JSON.stringify({model:'demo:latest',use:'Daily use',priority:'Balanced',think:false,options:{num_ctx:4096,num_predict:1024,temperature:.6,top_p:.9,top_k:40,repeat_penalty:1.05,num_thread:2}}));
 const env={...process.env,LOCALAPPDATA:root,HOME:root,XDG_DATA_HOME:path.join(root,'data')};
 const children=[];let browser,server;
 const names=['demo:latest','coding:latest'];let simulateDeleteFailure=true;
 function respond(res,v){res.setHeader('Content-Type','application/json');res.end(JSON.stringify(v))}
 server=http.createServer(async(req,res)=>{
  let raw='';for await(const c of req)raw+=c;let b={};try{b=JSON.parse(raw||'{}')}catch{}
  if(req.method==='DELETE'&&req.url==='/api/delete'){if(simulateDeleteFailure){simulateDeleteFailure=false;res.statusCode=500;return respond(res,{error:'deliberate cleanup failure'})};let i=names.indexOf(b.model);if(i<0){res.statusCode=404;return respond(res,{error:'missing model'})};names.splice(i,1);return respond(res,{ok:true})}
  if(req.url==='/api/version')return respond(res,{version:'0.0-test'});
  if(req.url==='/api/tags')return respond(res,{models:names.map(name=>({name,size:1234567890}))});
  if(req.url==='/api/show')return respond(res,{capabilities:['completion','vision'],model_info:{'general.architecture':'demo','demo.context_length':8192}});
  if(req.url==='/api/ps')return respond(res,{models:[{name:'coding:latest',size:1234567890,size_vram:1000000000}]});
  if(req.url==='/api/chat'&&b.messages?.at(-1)?.content==='fail-draft'){res.statusCode=500;return respond(res,{error:'deliberate test failure'})}
  if(req.url==='/api/chat'){res.setHeader('Content-Type','application/x-ndjson');res.end(JSON.stringify({message:{role:'assistant',content:'**Test reply**'},done:false})+'\n'+JSON.stringify({message:{role:'assistant',content:''},done:true,eval_count:24,eval_duration:1000000000})+'\n');return}
  res.statusCode=404;respond(res,{error:'unknown endpoint'});
 });
 await new Promise((ok,fail)=>{server.once('error',fail);server.listen(11434,'127.0.0.1',ok)});
 async function launch(p){
  const child=spawn(p,['--no-browser'],{env,stdio:['ignore','pipe','inherit']});children.push(child);
  return new Promise((resolve,reject)=>{let buf='';const timer=setTimeout(()=>reject(Error('Application did not launch')),20000);child.stdout.on('data',x=>{buf+=x;let m=buf.match(/http:\/\/127\.0\.0\.1:\d+\/(?:\?chat=1)?#\w{64}/);if(m){clearTimeout(timer);resolve(m[0])}});child.once('error',reject);child.once('exit',x=>reject(Error('App exited '+x)))})
 }
 async function api(url,route,body={}){
  const u=new URL(url);let r=await fetch(u.origin+'/api/'+route,{method:'POST',headers:{'Content-Type':'application/json','X-LocalAI-Token':u.hash.slice(1)},body:JSON.stringify(body)});if(!r.ok)throw Error(route+' '+await r.text());return r.json()
 }
 try{
  const advisor=await launch(binary);
  if(advisor.includes('?chat=1'))throw Error('Analyzer opened in chat mode');
  await api(advisor,'shortcut');
  const installed=path.join(appdir,'LocalAI-Chat');let a=fs.statSync(installed);
  await api(advisor,'shortcut');let b=fs.statSync(installed);
  if(a.ino!==b.ino||a.mtimeMs!==b.mtimeMs)throw Error('Chat executable copied twice');
  const chat=await launch(installed);if(!chat.includes('?chat=1'))throw Error('Installed app did not open directly in chat mode');
  browser=await chromium.launch({...(process.env.LOCALAI_TEST_BROWSER?{executablePath:process.env.LOCALAI_TEST_BROWSER}:{channel:'chrome'}),headless:true,args:['--no-sandbox']});
  let page=await browser.newPage({viewport:{width:1200,height:950},deviceScaleFactor:1});
  await page.goto(advisor);
  await page.locator('#portableMode').check();
  await page.locator('#portableNotice').waitFor({state:'visible'});
  await page.keyboard.press('Escape');
  if(await page.locator('#portableMode').isChecked())throw Error('Portable cancellation did not reset checkbox');
  if(fs.existsSync(path.join(root,'LocalAI-Portable')))throw Error('Portable cancellation wrote destination');
  await page.goto(chat);
  await page.waitForFunction(()=>document.getElementById('model').options.length===2&&!document.getElementById('send').disabled);
  await page.locator('#model').selectOption('coding:latest');
  await page.waitForFunction(()=>document.getElementById('model').value==='coding:latest'&&!document.getElementById('send').disabled);
  await page.locator('#chatMenu').evaluate(e=>e.open=true);await page.locator('#chatLocal').check();await page.locator('#applyLocations').click();await page.waitForFunction(()=>!document.getElementById('send').disabled);await page.locator('#prompt').fill('Test chat');
  await page.locator('#send').click();
  await page.waitForFunction(()=>document.getElementById('transcript').innerText.includes('Test reply')&&document.getElementById('history').options.length===1&&!document.getElementById('send').disabled);
  const items=await api(chat,'history',{Action:'list'});if(items.length!==1)throw Error('History not saved');
  const row=await api(chat,'history',{Action:'load',ID:items[0].ID});if(row.Messages.length!==2)throw Error('History incomplete');
  await page.locator('#benchmark').click();await page.waitForFunction(()=>document.getElementById('info').innerText.includes('24.00 tokens/s')&&!document.getElementById('send').disabled);
  await page.locator('details').filter({has:page.locator('#temperature')}).locator('summary').click();await page.locator('#temperature').fill('0.2');await page.locator('#saveSettings').click();
  await page.waitForFunction(()=>document.getElementById('status').innerText==='Settings saved.'&&!document.getElementById('send').disabled);
  const backup=await api(chat,'backup');if(!backup.Profiles.some(c=>c.model==='coding:latest'&&c.options.temperature===.2))throw Error('Profile not persisted');
  await page.locator('#prompt').fill('line one');await page.locator('#prompt').press('Shift+Enter');await page.locator('#prompt').type('line two');
  if((await page.locator('#prompt').inputValue())!=='line one\nline two')throw Error('Shift+Enter failed');
  const before=await page.locator('#transcript .turn').count();
  await page.locator('#prompt').evaluate(el=>el.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',isComposing:true,bubbles:true})));
  if(await page.locator('#transcript .turn').count()!==before)throw Error('IME sent a message');
  await page.locator('#prompt').fill('fail-draft');await page.locator('#prompt').press('Enter');
  await page.waitForFunction(()=>!document.getElementById('send').disabled&&document.getElementById('technicalText').textContent.includes('deliberate test failure'));
  if(await page.locator('#prompt').inputValue()!=='fail-draft')throw Error('Failed request lost draft');
  if(await page.locator('#transcript .turn').count()!==before)throw Error('Failed request left duplicate transcript turns');
  await page.locator('#chatMenu').evaluate(e=>e.open=true);await page.locator('#deleteChat').click();await page.locator('dialog[open]').waitFor({state:'visible'});await page.keyboard.press('Escape');
  if((await api(chat,'history',{Action:'list'})).length!==1)throw Error('Cancelled deletion changed history');
  const chatID=items[0].ID;
  let memory=await api(chat,'memory',{Action:'create',Origin:'local',ConversationID:chatID,Content:'my name is retained',Category:'name'});let retained=memory.View.Entries.flatMap(x=>x.Copies).find(c=>c.Record.Content==='my name is retained').Record;
  await page.locator('#deleteChat').click();await page.locator('dialog[open]').waitFor({state:'visible'});if(await page.locator('#deleteChatMemory').isChecked())throw Error('Delete memory checkbox preselected');await page.locator('dialog[open]').getByRole('button',{name:'Delete chat',exact:true}).click();await page.waitForFunction(()=>!document.querySelector('dialog[open]')&&!busy);
  memory=await api(chat,'memory',{Action:'list'});if(!memory.View.Entries.flatMap(x=>x.Copies).some(c=>c.Record.ID===retained.ID))throw Error('Unchecked deletion removed memory');
  await page.locator('#prompt').fill('Ricorda che mi chiamo EditorTest');await page.locator('#prompt').press('Enter');await page.waitForFunction(()=>!busy&&document.getElementById('prompt').value==='');memory=await api(chat,'memory',{Action:'list'});let optIn=memory.View.Entries.flatMap(x=>x.Copies).find(c=>c.Record.Content==='mi chiamo EditorTest').Record;
  await page.locator('#chatMenu').evaluate(e=>e.open=true);await page.locator('#deleteChat').click();await page.locator('#deleteChatMemory').check();await page.locator('dialog[open]').getByRole('button',{name:'Delete chat',exact:true}).click();await page.waitForFunction(()=>!document.querySelector('dialog[open]')&&!busy);memory=await api(chat,'memory',{Action:'list'});if(memory.View.Entries.flatMap(x=>x.Copies).some(c=>c.Record.ID===optIn.ID))throw Error('Opt-in deletion retained exclusive memory');if(!memory.View.Entries.flatMap(x=>x.Copies).some(c=>c.Record.ID===retained.ID))throw Error('Other chat memory deleted');
  await page.locator('#prompt').fill('Dimentica il mio nome');await page.locator('#prompt').press('Enter');await page.waitForFunction(()=>!busy&&document.getElementById('prompt').value==='');memory=await api(chat,'memory',{Action:'list'});if(memory.View.Entries.length)throw Error('Composer forgetting did not mutate memory');
  await api(chat,'memory',{Action:'create',Origin:'local',Content:'unrelated memory'});await page.locator('#prompt').fill('Non ricordare più questa informazione');await page.locator('#prompt').press('Enter');await page.locator('dialog[open]').waitFor({state:'visible'});if(await page.locator('dialog[open] input:checked').count())throw Error('Ambiguous forgetting preselected scope');await page.keyboard.press('Escape');await page.waitForFunction(()=>!busy);if(await page.locator('#prompt').inputValue()!=='Non ricordare più questa informazione')throw Error('Cancelled forget lost draft');if(!(await api(chat,'memory',{Action:'list'})).View.Entries.length)throw Error('Cancelled forget deleted memory');
  // Every row acts on its own model, with no selection or deletion on Cancel.
  let originalSelection=await page.locator('#model').inputValue(),modelRow=page.locator('#modelRows [role=listitem]').filter({hasText:'demo:latest'});await modelRow.getByRole('button').click();await page.locator('dialog[open]').waitFor({state:'visible'});if(await page.locator('#model').inputValue()!==originalSelection)throw Error('Delete row changed selected model');await page.keyboard.press('Escape');if(!names.includes('demo:latest'))throw Error('Canceled model deletion changed files');await modelRow.getByRole('button').click();await page.locator('dialog[open] input[type=checkbox]').check();await page.locator('dialog[open]').getByRole('button',{name:'Delete model',exact:true}).click();await page.waitForFunction(()=>!modelDeleting&&!busy);if(!names.includes('demo:latest'))throw Error('Failed delete hid model');if(!(await page.locator('#technicalText').textContent()).includes('deliberate cleanup failure'))throw Error('Partial deletion error was hidden');await modelRow.getByRole('button').click();await page.locator('dialog[open] input[type=checkbox]').check();await page.locator('dialog[open]').getByRole('button',{name:'Delete model',exact:true}).click();await page.waitForFunction(()=>!modelDeleting&&!busy);if(names.includes('demo:latest'))throw Error('Per-row model delete did not call backend');if(!(await api(chat,'memory',{Action:'list'})).View.Entries.length)throw Error('Model deletion removed memory');
  names.splice(0);await page.locator('#refresh').click();await page.waitForFunction(()=>!busy&&cfg===null);if(await page.locator('#send').isDisabled())throw Error('Missing model disabled memory commands');
  await page.locator('#prompt').fill('Ricorda che mi chiamo ModelIndependentExample');await page.locator('#prompt').press('Enter');await page.waitForFunction(()=>!busy&&document.getElementById('prompt').value==='');await page.locator('#prompt').fill('Dimentica il mio nome');await page.locator('#prompt').press('Enter');await page.waitForFunction(()=>!busy&&document.getElementById('prompt').value==='');memory=await api(chat,'memory',{Action:'list'});if(memory.View.Entries.flatMap(x=>x.Copies).some(c=>c.Record.Content.includes('ModelIndependentExample')))throw Error('Forgetting required an installed model');
  fs.mkdirSync(out,{recursive:true});await page.screenshot({path:path.join(out,'chat-application.png'),fullPage:true});
  console.log('Passed: separate app launch, no duplicate executable, model switch, history, benchmark and profile persistence. Screenshot uses synthetic Ollama responses.');
 }finally{if(browser)await browser.close();for(const child of children)child.kill();await new Promise(ok=>server.close(ok));fs.rmSync(root,{recursive:true,force:true})}
})().catch(e=>{console.error(e);process.exitCode=1});
