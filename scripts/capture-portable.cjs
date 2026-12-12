const {spawn}=require('node:child_process');
const fs=require('node:fs');
const {chromium}=require('playwright');
const [binary,platform,out]=process.argv.slice(2);
(async()=>{
 fs.mkdirSync(out,{recursive:true});
 const app=spawn(binary,['--no-browser'],{stdio:['ignore','pipe','inherit']});
 let browser;
 try{
  const url=await new Promise((resolve,reject)=>{
   let buffer='';const timer=setTimeout(()=>reject(new Error('No local application URL')),20000);
   app.stdout.on('data',chunk=>{buffer+=chunk.toString();const m=buffer.match(/http:\/\/127\.0\.0\.1:\d+\/#\w{64}/);if(m){clearTimeout(timer);resolve(m[0])}});
   app.once('error',reject);app.once('exit',code=>reject(new Error('Application exited '+code)));
  });
  browser=await chromium.launch({channel:'chrome',headless:true,args:['--no-sandbox']});
  const page=await browser.newPage({viewport:{width:1150,height:960},deviceScaleFactor:1});
  await page.goto(url);
  await page.waitForFunction(()=>document.getElementById('language').options.length===10);
  page.on('dialog',d=>d.accept());
  const expected={it:'Rileva hardware',es:'Detectar hardware',fr:'Détecter le matériel',de:'Hardware erkennen',pt:'Detetar hardware',ru:'Определить оборудование',zh:'自动检测硬件',ja:'ハードウェア自動検出',hi:'हार्डवेयर स्वतः पहचानें',en:'Auto-detect hardware'};
  for(const [code,caption] of Object.entries(expected)){
   await page.locator('#language').selectOption(code);
   await page.waitForFunction(({code,caption})=>document.documentElement.lang===code&&document.getElementById('detect').textContent===caption,{code,caption});
   if(await page.locator('#Kind').inputValue()!=='Standard')throw Error('Localized value changed: '+code);
   await page.locator('#Use').selectOption('Coding');
   if(await page.locator('#Use').inputValue()!=='Coding')throw Error('Localized coding value changed: '+code);
   if(code==='it'){await page.screenshot({path:out+'/'+platform+'-italian.png',fullPage:true});await page.reload();await page.waitForFunction(()=>document.documentElement.lang==='it'&&document.getElementById('language').value==='it');}
  }
  await page.locator('#Use').selectOption('Daily use');
  await page.locator('#detect').click();
  await page.waitForFunction(()=>!document.getElementById('detect').disabled,{},{timeout:30000});
  if(!(await page.locator('#status').innerText()).includes('Detected.'))throw Error('Hardware detection failed');
  await page.screenshot({path:out+'/'+platform+'-advisor.png',fullPage:true});
  await page.locator('#Kind').selectOption('Uncensored');
  await page.screenshot({path:out+'/'+platform+'-model-type.png'});
  await page.locator('#Kind').selectOption('Standard');
  await page.locator('#analyze').click();
  await page.waitForFunction(()=>!document.getElementById('analyze').disabled,{},{timeout:120000});
  if(await page.locator('#choice option').count()>0 && !(await page.locator('#result').innerText()).includes('No model selected')){
   await page.screenshot({path:out+'/'+platform+'-results.png',fullPage:true});
  }
 }finally{if(browser)await browser.close();app.kill()}
})().catch(e=>{console.error(e);process.exitCode=1});
