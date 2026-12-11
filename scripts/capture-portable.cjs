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
  await page.goto(url);await page.locator('#detect').click();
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
