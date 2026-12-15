// Inspect only the container headers. No game data leaves the device.
async function inspectGame(file) {
  const fail = message => { throw Error(message) }
  if (file.size > 8 * 2**30) fail('O limite é de 8 GiB por arquivo.')
  async function read(offset, size) {
    if (offset + size > file.size) fail('H01 · Cabeçalho incompleto ou posição inválida. Confira a cópia do jogo.')
    const view = new DataView(await file.slice(offset, offset + size).arrayBuffer())
    return {u32: i => view.getUint32(i,true), sig: i => view.getUint32(i,false), view}
  }
  const start = await read(0,4)
  if (start.sig(0) === 0x43504b20) return 'CPK detectado. O conteúdo será conferido na geração.'
  if (start.sig(0) === 0x504b0304) return 'ZIP detectado. O jogo será conferido ao extrair.'
  let head = await read(0,512), base = 0, type = 'NCCH'
  if (head.sig(256) === 0x4e435344) {
    base = head.u32(0x120)*512
    type = '3DS'
  } else if (head.u32(0) === 0x2020 && head.sig(256) !== 0x4e434348) {
    type = 'CIA'
    for (const offset of [0,8,12,16]) base += Math.ceil(head.u32(offset)/64)*64
  }
  head = await read(base,512)
  if (head.sig(256) !== 0x4e434348) fail('H02 · '+type+' sem cabeçalho NCCH legível. Verifique se é o jogo base. Pode haver criptografia externa.')
  if (head.view.getBigUint64(0x118,true) !== 0x00040000001D7600n) fail('H03 · Jogo ou região incompatível. Selecione Persona Q2 EUR.')
  const unit = 512 * 2**head.view.getUint8(0x18e)
  if (unit > 65536) fail('H04 · Unidade NCCH inválida.')
  const pos = base + head.u32(0x1b0)*unit, length = head.u32(0x1b4)*unit
  const prefix = type+' · Persona Q2 EUR · '
  if (length < 0x1028) fail(prefix+'R01 · RomFS ausente ou pequeno demais. Verifique se é o jogo base.')
  if (pos+length > file.size) fail(prefix+'R02 · O RomFS ultrapassa o fim do arquivo. Verifique se a cópia está completa. Tamanho em bytes '+file.size+', mínimo indicado '+(pos+length)+'.')
  const rom = await read(pos,4)
  if (rom.sig(0) !== 0x49564643) {
    if (!(head.view.getUint8(0x18f)&4)) fail(prefix+'R03 · O cabeçalho indica criptografia e a assinatura IVFC não foi encontrada. Use o data.cpk original extraído ou uma cópia descriptografada.')
    fail(prefix+'R04 · O cabeçalho indica dados abertos, mas falta a assinatura IVFC. Confira a extração ou selecione o data.cpk original.')
  }
  return prefix+'RomFS detectado. A tradução será conferida na geração.'
}
