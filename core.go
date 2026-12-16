package main

import (
	"bytes"
	"crypto/sha256"

	"encoding/binary"

	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Patch struct {
	Before, After, Previous string
	Length                  int
	Edits, Upgrade          []struct {
		At   int
		Data []byte
	}
}

var patches = map[string]Patch{}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func check(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func guard(fn func()) (err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	fn()
	return
}
func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

const mb = 1 << 20

func readAt(f *os.File, off, n int) []byte {
	check(off >= 0 && n >= 0 && n <= 128*mb, "Tamanho de entrada inválido")
	b := make([]byte, n)
	_, e := f.ReadAt(b, int64(off))
	must(e)
	return b
}

var le = binary.LittleEndian
var be = binary.BigEndian

type field struct {
	n    int
	s    string
	at   int
	mask []byte
}

func (v field) set(f *os.File, n int) {
	w := len(v.mask)
	check(w > 0 && w <= 8 && n >= 0 && n>>(8*w) == 0, "Campo CPK incompatível")
	b := make([]byte, w)
	for i := range b {
		b[i] = byte(n>>(8*(w-i-1))) ^ v.mask[i]
	}
	_, e := f.WriteAt(b, int64(v.at))
	must(e)
}

type row map[string]field

func table(f *os.File, start int, sig string, use func(row)) {
	h := readAt(f, start, 16)
	check(string(h[:4]) == sig, "Selecione o data.cpk original do Persona Q2 EUR.")
	b := readAt(f, start+16, int(le.Uint64(h[8:])))
	key := make([]byte, len(b))
	if string(b[:4]) != "@UTF" {
		k := byte(95)
		for i := range b {
			key[i] = k
			b[i] ^= k
			k *= 21
		}
	}
	check(string(b[:4]) == "@UTF", "Índice CPK não reconhecido")
	u := func(i int) int { return int(be.Uint32(b[i:])) }
	rows, ss, cols, w, count := 8+u(8), 8+u(12), int(be.Uint16(b[24:])), int(be.Uint16(b[26:])), u(28)
	check(cols <= 256 && count <= 100000 && rows+w*count <= len(b), "Tabela CPK inválida")
	str := func(i int) string {
		z := b[ss+i:]
		n := bytes.IndexByte(z, 0)
		check(n >= 0 && n <= 4096, "Nome de entrada inválido")
		return string(z[:n])
	}
	type def struct {
		name    string
		t, mode byte
		v       field
	}
	var defs []def
	value := func(t byte, pos *int) field {
		n := []int{1, 1, 2, 2, 4, 4, 8, 8, 4, 8, 4, 8}[t]
		i := *pos
		*pos += n
		v := field{}
		for _, c := range b[i : i+n] {
			v.n = v.n*256 + int(c)
		}
		if t == 10 {
			v.s = str(v.n)
		}
		return v
	}
	pos := 32
	for i := 0; i < cols; i++ {
		flag := b[pos]
		d := def{name: str(u(pos + 1)), mode: flag >> 4, t: flag & 15}
		pos += 5
		switch d.mode {
		case 3:
			d.v = value(d.t, &pos)
		case 1, 5:
		default:
			panic("Coluna CPK desconhecida")
		}
		defs = append(defs, d)
	}
	for i := 0; i < count; i++ {
		pos = rows + i*w
		r := row{}
		for _, d := range defs {
			v := d.v
			if d.mode == 5 {
				old := pos
				v = value(d.t, &pos)
				v.at = start + 16 + old
				v.mask = key[old:pos]
			}
			r[d.name] = v
		}
		use(r)
	}
}

type entry struct {
	path                  string
	at, n, total          int
	offset, size, extract field
}
type index struct {
	files       map[string]entry
	base, align int
}

func scan(f *os.File) index {
	var h row
	table(f, 0, "CPK ", func(r row) { h = r })
	toc := h["TocOffset"].n
	d := index{map[string]entry{}, min(toc, h["ContentOffset"].n), h["Align"].n}
	if d.align == 0 {
		d.align = 2048
	}
	check(d.align > 0 && d.align <= 65536, "Alinhamento desconhecido")
	table(f, toc, "TOC ", func(r row) {
		name := strings.TrimPrefix(strings.TrimLeft(strings.ReplaceAll(r["DirName"].s+"/"+r["FileName"].s, "\\", "/"), "/"), "./")
		path := strings.ToLower(name)
		n := r["FileSize"].n
		t := r["ExtractSize"].n
		if t == 0 {
			t = n
		}
		if _, ok := patches[path]; ok {
			_, dup := d.files[path]
			check(!dup, "Entrada duplicada: "+path)
		}
		d.files[path] = entry{name, d.base + r["FileOffset"].n, n, t, r["FileOffset"], r["FileSize"], r["ExtractSize"]}
	})
	return d
}
func unpack(b []byte, t int) []byte {
	if !bytes.HasPrefix(b, []byte("CRILAYLA")) {
		check(len(b) == t, "Tamanho inesperado")
		return b
	}
	pos := int(le.Uint32(b[12:])) + 16
	check(t >= 256 && t <= 22*mb && int(le.Uint32(b[8:]))+256 == t && pos+256 <= len(b), "CRILAYLA inválido")
	out := make([]byte, t)
	copy(out[:256], b[pos:])
	bits, pool := 0, 0
	get := func(k int) int {
		for bits < k {
			pos--
			check(pos >= 16, "Dados incompletos")
			pool = pool*256 + int(b[pos])
			bits += 8
		}
		bits -= k
		x := pool >> bits
		pool &= (1 << bits) - 1
		return x
	}
	for i := t; i > 256; {
		if get(1) == 0 {
			i--
			out[i] = byte(get(8))
			continue
		}
		dist, run := get(13)+3, 3
		for j := 0; ; j++ {
			k := []int{2, 3, 5, 8}[min(j, 3)]
			v := get(k)
			run += v
			if v != (1<<k)-1 {
				break
			}
		}
		check(i-run >= 256 && i+dist <= t, "Referência CRILAYLA inválida")
		for ; run > 0; run-- {
			i--
			out[i] = out[i+dist]
		}
	}
	return out
}
func (v entry) read(f *os.File) []byte {
	check(v.n <= 22*mb && v.total <= 22*mb, "Arquivo acima do limite")
	return unpack(readAt(f, v.at, v.n), v.total)
}
func verify(f *os.File, d index, translated bool) map[string][]byte {
	results := map[string][]byte{}
	changed := false
	for p, x := range patches {
		v, ok := d.files[p]
		check(ok, "Versão incompatível. Ausente: "+p)
		b := v.read(f)
		if !translated {
			h := hash(b)
			if h == x.After {
				continue
			}
			if h == x.Previous {
				x.Before = x.Previous
				x.Edits = x.Upgrade
			}
			changed = true
			check(h == x.Before, "Use o original EUR ou o patch 0.13. Divergência em "+p)
			if x.Length != 0 {
				check(x.Length > 0 && x.Length <= 22*mb, "Tamanho inválido")
				b = append(make([]byte, 0, x.Length), b[:min(len(b), x.Length)]...)
				b = b[:x.Length]
			}
			for _, e := range x.Edits {
				check(e.At >= 0 && e.At <= len(b)-len(e.Data), "Edição inválida em "+p)
				copy(b[e.At:e.At+len(e.Data)], e.Data)
			}
		}
		check(hash(b) == x.After, "Falha na conferência de "+p)
		results[p] = b
	}
	check(translated || changed, "Este pacote já está traduzido.")
	return results
}
func open(p string) *os.File { f, e := os.Open(p); must(e); return f }
func create(p string) *os.File {
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	must(e)
	return f
}
func temp(dir, prefix string) string { p, e := os.MkdirTemp(dir, prefix); must(e); return p }

type progress func(string)

func generate(src, dir string, only bool, log progress) string {
	f := open(src)
	defer f.Close()
	log("Conferindo os arquivos originais…")
	d := scan(f)
	ready := verify(f, d, false)
	mirrorPacks(f, d, ready)
	if only {
		return ""
	}
	root := temp(dir, "Oficina-")
	dest := filepath.Join(root, "romfs")
	must(os.Mkdir(dest, 0700))
	name := filepath.Join(dest, "data.cpk")
	done := false
	defer func() {
		if !done {
			os.Remove(name)
		}
	}()
	g := create(name)
	defer g.Close()
	st, e := f.Stat()
	must(e)
	buf := make([]byte, 4*mb)
	var n int64
	last := -1
	for n < st.Size() {
		nr, er := f.Read(buf)
		must(er)
		check(nr > 0, "Leitura interrompida")
		_, e = g.Write(buf[:nr])
		must(e)
		n += int64(nr)
		pc := int(100 * n / st.Size())
		if pc != last {
			log(fmt.Sprintf("Copiando o pacote original… %d%%", pc))
			last = pc
		}
	}
	log("Aplicando a tradução e verificando o resultado…")
	for p, b := range ready {
		v := d.files[p]
		at := v.at
		if len(b) != v.total {
			v.extract.set(g, len(b))
		}
		if len(b) != v.n {
			at = (int(n) + d.align - 1) / d.align * d.align
			n = int64(at + len(b))
			v.offset.set(g, at-d.base)
			v.size.set(g, len(b))
		}
		_, e = g.WriteAt(b, int64(at))
		must(e)
	}
	must(g.Sync())
	checked := scan(g)
	verify(g, checked, true)
	for name, b := range ready {
		if _, ok := patches[name]; !ok {
			check(bytes.Equal(checked.files[name].read(g), b), "Falha no pacote "+name)
		}
	}
	must(g.Close())
	done = true
	return name
}

// Match nested assets by full digest. Leave different layouts and unknown files intact.
func mirrorArc(b []byte, replacements map[string][]byte) []byte {
	if len(b) < 40 {
		return nil
	}
	count := int(le.Uint32(b))
	if count < 1 || count > 2048 {
		return nil
	}
	at := 4
	var out bytes.Buffer
	out.Write(b[:4])
	changed := false
	for i := 0; i < count; i++ {
		if at > len(b)-36 {
			return nil
		}
		out.Write(b[at : at+32])
		size := int(le.Uint32(b[at+32:]))
		at += 36
		if size > len(b)-at {
			return nil
		}
		data := b[at : at+size]
		if repl, ok := replacements[hash(data)]; ok {
			data = repl
			changed = true
		}
		if out.Len()+4+len(data) > 22*mb {
			return nil
		}
		must(binary.Write(&out, le, uint32(len(data))))
		out.Write(data)
		at += size
	}
	if at != len(b) || !changed {
		return nil
	}
	return out.Bytes()
}
func mirrorPacks(f *os.File, d index, ready map[string][]byte) {
	repl := map[string][]byte{}
	for name, b := range ready {
		x := patches[name]
		repl[x.Before] = b
		if x.Previous != "" {
			repl[x.Previous] = b
		}
	}
	for name, v := range d.files {
		if _, ok := patches[name]; ok || !strings.HasSuffix(name, ".arc") || !strings.Contains(name, "/pack/") || v.n > 22*mb || v.total > 22*mb {
			continue
		}
		if b := mirrorArc(v.read(f), repl); b != nil {
			ready[name] = b
		}
	}
}
