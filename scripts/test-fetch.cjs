// Download public integration fixtures, with bounded transient retries. Every
// caller independently verifies the publisher's expected file hash afterwards.
// This helper changes neither application downloads nor offline inference tests.
async function fixtureFetch(url){
 for(let attempt=0;attempt<3;attempt++){
  let response;
  try{
   response=await fetch(url,{signal:AbortSignal.timeout(120000)});
   if(!response.ok){let error=Error('Fixture HTTP '+response.status+' for '+url);error.status=response.status;throw error}
   return new Response(await response.arrayBuffer());
  }catch(error){
   if(response?.body&&!response.body.locked)await response.body.cancel().catch(()=>{});
   if(attempt===2||error.status&&![408,429,500,502,503,504].includes(error.status))throw error;
   console.log('Retrying public integration fixture after transient failure: '+error.message);
   await new Promise(ok=>setTimeout(ok,1000*(attempt+1)));
  }
 }
}
module.exports={fixtureFetch};
