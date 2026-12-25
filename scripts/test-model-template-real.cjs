// Real inference using the publisher's original template as an offline sidecar.
// Only the GGUF metadata key is changed in this explicit test fixture; tensor
// offsets and bytes remain unchanged. This is not a new publisher model.
module.exports=async function testModelTemplate({root,file,analyzer,chat,api,request}){
 const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict'),crypto=require('node:crypto');
 const digest=b=>crypto.createHash('sha256').update(b).digest('hex'),data=path.join(root,'LocalAI-Universal'),original=fs.readFileSync(file),hash=digest(original);
 const records=fs.readdirSync(path.join(data,'gguf')).filter(n=>n.endsWith('.json')).map(n=>JSON.parse(fs.readFileSync(path.join(data,'gguf',n))));
 const source=records.find(m=>m.Hash===hash);assert.ok(source?.Template,'Real fixture lacks a model-provided template');
 const fixture=Buffer.from(original),key=Buffer.from('tokenizer.chat_template'),replacement=Buffer.from('tokenizer.null_template');assert.equal(key.length,replacement.length);
 let offset=fixture.indexOf(key);assert.ok(offset>=8);assert.equal(Number(fixture.readBigUInt64LE(offset-8)),key.length);replacement.copy(fixture,offset);
 const name='Template offline-é-日本語.gguf',template=Buffer.from(source.Template),form=new FormData();
 form.append('manifest',JSON.stringify([{Name:'chat_template.jinja',Size:template.length},{Name:name,Size:fixture.length}]));
 form.append('files',new Blob([template]),'chat_template.jinja');form.append('files',new Blob([fixture]),name);
 const u=new URL(analyzer),response=await fetch(u.origin+'/api/model/upload-bundle',{method:'POST',headers:{'X-LocalAI-Token':u.hash.slice(1)},body:form}),result=await response.json();assert.ok(response.ok&&result.ok,JSON.stringify(result));assert.equal(result.Added.length,1);
 const modelName=result.Added[0];await api(chat,'model/select',{Name:modelName});
 const answer=await(await request(chat,'chat',{Messages:[{role:'user',content:'Say hello.'}],CPU:true})).text();assert.ok(!answer.includes('"error"')&&answer.includes('"done":true'),answer);assert.match(answer,/"content":"[^"]+/);
 const registered=JSON.parse(fs.readFileSync(path.join(data,'gguf',digest(Buffer.from(modelName))+'.json')));assert.equal(registered.TemplateOrigin,'local');assert.equal(registered.TemplateHash,digest(template));assert.equal(registered.Hash,digest(fixture));assert.equal(fs.readFileSync(path.join(data,'cache','chat-templates',registered.TemplateHash+'.jinja'),'utf8'),source.Template);
 assert.equal(digest(fs.readFileSync(file)),hash,'Original published fixture changed');assert.equal(digest(fs.readFileSync(path.join(data,'gguf',source.File))),hash,'Original installed weights changed');
 await api(chat,'model/unload');await api(chat,'model/delete',{Name:modelName,Confirm:modelName});await api(chat,'model/select',{Name:'smoke:latest'});
 console.log('Real CPU inference passed with automatically integrated model-provided offline sidecar; original model weights unchanged. Explicit metadata-key fixture, no claimed universal template compatibility.');
};
