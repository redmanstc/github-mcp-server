import {readFileSync,writeFileSync,mkdirSync,lstatSync,rmSync} from 'node:fs';
import {join,resolve,basename} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';

export function packageBinary(src,out,meta){
 const {commit,goos,goarch,run_id,run_attempt}=meta;
 if(!/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(commit)||
 !['linux','windows','darwin'].includes(goos)||
 !['amd64','arm64'].includes(goarch)||
 !/^[1-9][0-9]*$/.test(run_id)||!/^[1-9][0-9]*$/.test(run_attempt))throw Error('invalid build identity');
 const suffix=goos==='windows'?'.exe':'';
 if(basename(src)!=='github-mcp-server'+suffix||!lstatSync(src).isFile())throw Error('invalid binary source');
 const data=readFileSync(src);
 if(!data.length)throw Error('empty binary');
 const filename='github-mcp-server-'+goos+'-'+goarch+suffix;
 const manifest={schema_version:1,commit,goos,goarch,run_id,run_attempt,filename,bytes:data.length,sha256:createHash('sha256').update(data).digest('hex')};
 mkdirSync(out);
 try {
 writeFileSync(join(out,filename),data,{flag:'wx',mode:0o755});
 writeFileSync(join(out,'manifest.json'),JSON.stringify(manifest,null,2)+'\n',{flag:'wx'});
 }catch(e){rmSync(out,{recursive:true,force:true});throw e}
 return manifest;
}
if(process.argv[1]&&resolve(process.argv[1])===fileURLToPath(import.meta.url)){
 const commit=execFileSync('git',['rev-parse','HEAD'],{encoding:'utf8'}).trim();
 if(commit!==process.env.GITHUB_SHA)throw Error('checkout pin mismatch');
 const [goos,goarch]=execFileSync('go',['env','GOOS','GOARCH'],{encoding:'utf8'}).trim().split(/\s+/);
 const meta={commit,goos,goarch,run_id:process.env.GITHUB_RUN_ID,run_attempt:process.env.GITHUB_RUN_ATTEMPT};
 const m=packageBinary('github-mcp-server'+(goos==='windows'?'.exe':''),'dist-oa05f',meta);
 console.log(JSON.stringify(m));
}
