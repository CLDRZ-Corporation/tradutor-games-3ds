const assert = require('node:assert/strict')
const fs = require('node:fs')
const inspect = Function(fs.readFileSync('check.js','utf8')+';return inspectGame')()
async function test(){
 for(const kind of ['3ds','cia']){
  const base=kind==='3ds'?0x4000:0x20c0
  const b=Buffer.alloc(base+0x3000)
  if(kind==='3ds'){b.write('NCSD',256);b.writeUInt32LE(32,0x120)}
  else{b.writeUInt32LE(0x2020);b.writeUInt32LE(1,8);b.writeUInt32LE(32,12)}
  const h=b.subarray(base)
  h.write('NCCH',256);h.writeBigUInt64LE(0x00040000001D7600n,0x118)
  h.writeUInt32LE(8,0x1b0)
  await assert.rejects(inspect(new Blob([b])),/R01/)
  h.writeUInt32LE(16,0x1b4)
  await assert.rejects(inspect(new Blob([b.subarray(0,-1)])),/R02/)
  await assert.rejects(inspect(new Blob([b])),/R03/)
  h[0x18f]=4
  await assert.rejects(inspect(new Blob([b])),/R04/)
  h.write('IVFC',4096)
  assert.match(await inspect(new Blob([b])),/RomFS detectado/)
  h.writeUInt32LE(0x500000,0x1b0)
  let bytes=0
  const large={size:4*2**30,slice(a,end){
    bytes+=end-a
    return a===base+0x500000*512?new Blob(['IVFC']):new Blob([b.subarray(a,end)])
  }}
  assert.match(await inspect(large),/RomFS detectado/)
  assert.equal(bytes,1032)
  console.log(kind,'OK',bytes)
 }
}
test().catch(e=>{console.error(e);process.exitCode=1})
