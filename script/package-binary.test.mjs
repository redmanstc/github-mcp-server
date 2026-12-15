import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,writeFileSync,readFileSync,rmSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {createHash} from 'node:crypto';
import {packageBinary} from './package-binary.mjs';
const meta={commit:'a'.repeat(40),goos:'linux',goarch:'amd64',run_id:'123',run_attempt:'1'};
test('copies exact bytes and binds manifest',()=>{
 const dir=mkdtempSync(join(tmpdir(),'artifact-'));
 try{
 const src=join(dir,'github-mcp-server'),out=join(dir,'dist');
 const b=Buffer.from([0,255,4]);writeFileSync(src,b);
 const m=packageBinary(src,out,meta);
 assert.deepEqual(readFileSync(join(out,m.filename)),b);
 assert.equal(m.sha256,createHash('sha256').update(b).digest('hex'));
 assert.equal(m.bytes,3);assert.equal(m.commit,meta.commit);
 assert.deepEqual(JSON.parse(readFileSync(join(out,'manifest.json'),'utf8')),m);
 assert.throws(()=>packageBinary(src,out,meta));
 }finally{rmSync(dir,{recursive:true,force:true})}
});
test('invalid pin or empty input does not publish',()=>{
 const dir=mkdtempSync(join(tmpdir(),'artifact-'));
 try{const src=join(dir,'github-mcp-server'),out=join(dir,'dist');
 writeFileSync(src,Buffer.from('a'));
 assert.throws(()=>packageBinary(src,out,{...meta,commit:'main'}));
 assert.equal(existsSync(out),false);
 writeFileSync(src,Buffer.alloc(0));assert.throws(()=>packageBinary(src,out,meta));
 assert.equal(existsSync(out),false);
 }finally{rmSync(dir,{recursive:true,force:true})}
});
test('windows extension and source identity',()=>{
 const dir=mkdtempSync(join(tmpdir(),'artifact-'));
 try{const src=join(dir,'github-mcp-server.exe');writeFileSync(src,'binary');
 const m=packageBinary(src,join(dir,'dist'),{...meta,goos:'windows'});
 assert.equal(m.filename,'github-mcp-server-windows-amd64.exe');
 }finally{rmSync(dir,{recursive:true,force:true})}
});
