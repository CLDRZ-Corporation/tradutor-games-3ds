package main

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
)

const limit = 8 << 30
const gameID = 0x00040000001D7600

func saveInput(dir, name string, r io.Reader) string {
	path := filepath.Join(dir, name)
	f := create(path)
	defer f.Close()
	n, e := io.Copy(f, io.LimitReader(r, limit+1))
	must(e)
	check(n > 0 && n <= limit, "Arquivo vazio ou maior que 8 GiB")
	must(f.Close())
	return path
}

func prepare(dir, path string, allowZip bool) string {
	f := open(path)
	defer f.Close()
	sig := string(readAt(f, 0, 4))
	if sig == "CPK " {
		return path
	}
	if allowZip && sig == "PK\x03\x04" {
		z, e := zip.OpenReader(path)
		must(e)
		defer z.Close()
		var pick *zip.File
		for _, v := range z.File {
			if v.FileInfo().IsDir() {
				continue
			}
			switch strings.ToLower(filepath.Ext(v.Name)) {
			case ".app", ".3ds", ".cia", ".cxi", ".cci", ".cpk":
				check(pick == nil, "O ZIP deve ter apenas um arquivo de jogo compatível")
				pick = v
			}
		}
		check(pick != nil && pick.UncompressedSize64 <= limit, "ZIP sem jogo compatível de até 8 GiB")
		r, e := pick.Open()
		must(e)
		defer r.Close()
		return prepare(dir, saveInput(dir, "game", r), false)
	}
	h := readAt(f, 0, 512)
	base := 0
	if string(h[256:260]) == "NCSD" {
		base = int(le.Uint32(h[0x120:])) * 512
	} else if le.Uint32(h) == 0x2020 && string(h[256:260]) != "NCCH" {
		for _, i := range []int{0, 8, 12, 16} {
			base += (int(le.Uint32(h[i:])) + 63) &^ 63
		}
	}
	h = readAt(f, base, 512)
	check(string(h[256:260]) == "NCCH", "Formato desconhecido ou conteúdo criptografado. Use data.cpk original.")
	check(le.Uint64(h[0x118:]) == gameID, "Esta edição aceita apenas Persona Q2 EUR")
	check(h[0x18e] <= 7, "H04 · Unidade NCCH inválida")
	unit := 512 << h[0x18e]
	rom := base + int(le.Uint32(h[0x1b0:]))*unit
	size := int(le.Uint32(h[0x1b4:])) * unit
	st, e := f.Stat()
	must(e)
	check(size >= 0x1028, "R01 · RomFS ausente ou pequeno demais. Selecione o jogo base.")
	check(int64(rom+size) <= st.Size(), "R02 · O RomFS ultrapassa o fim do arquivo. Confira se a cópia está completa.")
	if string(readAt(f, rom, 4)) != "IVFC" {
		check(h[0x18f]&4 != 0, "R03 · O cabeçalho indica criptografia e falta a assinatura IVFC. Use data.cpk original ou uma cópia descriptografada.")
		panic("R04 · Falta a assinatura IVFC apesar da indicação de dados abertos. Confira a extração ou use data.cpk original.")
	}
	// Standard 3DS IVFC with level 3 after the master hashes.
	iv := readAt(f, rom, 0x60)
	block := int(le.Uint32(iv[0x4c:]))
	check(block >= 9 && block <= 20, "Bloco IVFC inválido")
	align := 1 << block
	level := (0x60 + int(le.Uint32(iv[8:])) + align - 1) &^ (align - 1)
	meta := readAt(f, rom+level, 40)
	check(le.Uint32(meta) == 40, "RomFS não reconhecido")
	entries := readAt(f, rom+level+int(le.Uint32(meta[28:])), int(le.Uint32(meta[32:])))
	data := level + int(le.Uint32(meta[36:]))
	for len(entries) >= 32 {
		n := int(le.Uint32(entries[28:]))
		check(n <= len(entries)-32, "Nome RomFS truncado")
		if le.Uint32(entries) == 0 && string(entries[32:32+n]) == "d\x00a\x00t\x00a\x00.\x00c\x00p\x00k\x00" {
			off, l := le.Uint64(entries[8:]), le.Uint64(entries[16:])
			check(off <= limit && l <= limit && data+int(off+l) <= size, "Pacote fora do RomFS")
			return saveInput(dir, "package", io.NewSectionReader(f, int64(rom+data)+int64(off), int64(l)))
		}
		entries = entries[(32+n+3)&^3:]
	}
	panic("data.cpk não encontrado na raiz do RomFS")
}

func exportZip(w io.Writer, path, target string) {
	f := open(path)
	defer f.Close()
	name := "romfs/data.cpk"
	if target == "azahar" {
		name = "load/mods/00040000001D7600/" + name
	}
	z := zip.NewWriter(w)
	out, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	must(e)
	_, e = io.Copy(out, f)
	must(e)
	must(z.Close())
}
