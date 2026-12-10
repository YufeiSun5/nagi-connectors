import { createHash, createPrivateKey, createPublicKey, sign } from 'node:crypto'
import { mkdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs'
import { join } from 'node:path'

const [workers,output,version] = process.argv.slice(2)
if(!workers || !output || !/^\d+\.\d+\.\d+$/.test(version)) throw Error('Usage: node sign.mjs WORKERS OUTPUT VERSION (base64 PKCS8 key via stdin)')
const key=createPrivateKey({key:Buffer.from(readFileSync(0,'utf8').trim(),'base64'),format:'der',type:'pkcs8'})
if(createPublicKey(key).export({format:'pem',type:'spki'}).trim()!==readFileSync('publisher.pem','utf8').replaceAll('\r','').trim())throw Error('Wrong publisher key')
mkdirSync(output,{recursive:true})
const catalog=existsSync('catalog.json')?JSON.parse(readFileSync('catalog.json','utf8')):[]
for(const [os,platform] of [['Windows','win32'],['Linux','linux']]){
 for(const [id,name,example] of [['mysql','MySQL 8.4','user:password@tcp(host:3306)/database?tls=true'],['postgresql','PostgreSQL','postgresql://user:password@host/database?sslmode=verify-full'],['odbc','ODBC','DSN=Example;UID=user;PWD=password']]){
  const entry={id,version,platform,arch:'x64',name,example}
  const data=readFileSync(join(workers,'workers-'+os,id))
  const manifest=Buffer.from(JSON.stringify({...entry,format:1,sha256:createHash('sha256').update(data).digest('hex')}))
  const pkg={manifest:manifest.toString('base64'),signature:sign(null,manifest,key).toString('base64'),data:data.toString('base64')}
  writeFileSync(join(output,[id,version,platform,'x64'].join('-')+'.nagi-connector'),JSON.stringify(pkg))
  if(!catalog.some(c=>c.id===id&&c.version===version&&c.platform===platform&&c.arch==='x64'))catalog.push(entry)
 }
}
writeFileSync('catalog.json',JSON.stringify(catalog,null,2)+'\n')
