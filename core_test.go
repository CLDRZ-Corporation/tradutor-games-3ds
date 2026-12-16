package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFlow(t *testing.T) {
	dir := os.Getenv("FIXTURE")
	if dir == "" {
		t.Skip("Defina FIXTURE com a pasta dos CPKs simulados")
	}
	loadManifest(os.Getenv("MANIFEST"))
	for _, p := range []string{"test.cpk", "RomFS/data.cpk"} {
		src := filepath.Join(dir, p)
		root := t.TempDir()
		log := func(string) {}
		raw, e := os.ReadFile(src)
		must(e)
		generate(src, root, true, log)
		mod := generate(src, root, false, log)
		b, e := os.ReadFile(src)
		must(e)
		if !bytes.Equal(b, raw) {
			t.Fatal("original mudou")
		}
		if guard(func() { generate(mod, root, true, log) }) == nil {
			t.Fatal("aceitou pacote traduzido")
		}
		var buf bytes.Buffer
		exportZip(&buf, mod, "zeta")
		z, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		must(e)
		if z.File[0].Name != "romfs/data.cpk" {
			t.Fatal("zip")
		}
	}
}

func TestLargeOffset(t *testing.T) {
	p := filepath.Join(t.TempDir(), "large")
	g := create(p)
	defer g.Close()
	v := field{at: 3, mask: []byte{1, 2, 3, 4}}
	v.set(g, 2850000000)
	data := readAt(g, 3, 4)
	for i := range data {
		data[i] ^= v.mask[i]
	}
	if be.Uint32(data) != 2850000000 {
		t.Fatal("offset")
	}
}
func TestInvalidCPK(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "data.cpk")
	must(os.WriteFile(p, []byte("CPK "), 0600))
	if guard(func() { generate(p, dir, false, func(string) {}) }) == nil {
		t.Fatal("truncado")
	}
}
func TestDownload(t *testing.T) {
	dir := os.Getenv("FIXTURE")
	if dir == "" {
		t.Skip("Defina FIXTURE e MANIFEST")
	}
	loadManifest(os.Getenv("MANIFEST"))
	for target, path := range map[string]string{"zeta": "romfs/data.cpk", "azahar": "load/mods/00040000001D7600/romfs/data.cpk"} {
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		p, e := m.CreateFormFile("game", "data.cpk")
		must(e)
		f := open(filepath.Join(dir, "test.cpk"))
		_, e = io.Copy(p, f)
		must(e)
		f.Close()
		must(m.Close())
		req := httptest.NewRequest("POST", "/secret?dest="+target, &body)
		req.Header.Set("Content-Type", m.FormDataContentType())
		w := httptest.NewRecorder()
		site(req.Host, "/secret").ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		z, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
		must(e)
		r, e := z.Open(path)
		must(e)
		defer r.Close()
		mod := open(saveInput(t.TempDir(), "out", r))
		defer mod.Close()
		verify(mod, scan(mod), true)
	}
}

func TestUpgrade(t *testing.T) {
	old := os.Getenv("PREVIOUS")
	if old == "" {
		t.Skip("Defina PREVIOUS")
	}
	for _, name := range []string{"test.cpk", "RomFS/data.cpk"} {
		root := t.TempDir()
		raw, e := os.ReadFile(old)
		must(e)
		patches = nil
		must(json.Unmarshal(raw, &patches))
		log := func(string) {}
		mod := generate(filepath.Join(os.Getenv("FIXTURE"), name), root, false, log)
		z := create(filepath.Join(root, "pq2.zip"))
		exportZip(z, mod, "zeta")
		must(z.Close())
		loadManifest(os.Getenv("MANIFEST"))
		src := prepare(root, z.Name(), true)
		updated := generate(src, root, false, log)
		f := open(updated)
		verify(f, scan(f), true)
		f.Close()
	}
}

func TestNested(t *testing.T) {
	b := make([]byte, 40)
	b[0] = 1
	b[36] = 3
	b = append(b, 1, 2, 3)
	m := map[string][]byte{hash(b[40:]): []byte("longer")}
	got := mirrorArc(b, m)
	if len(got) != 46 || got[36] != 6 || string(got[40:]) != "longer" {
		t.Fatal("falha ao atualizar cópia interna")
	}
	if mirrorArc(got, m) != nil || mirrorArc(b[:42], m) != nil || mirrorArc(append(b, 0), m) != nil {
		t.Fatal("pacote inesperado")
	}
}
