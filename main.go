package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

//go:embed index.html
var template []byte

//go:embed check.js
var script []byte
var page = bytes.Replace(template, []byte("/*CHECK*/"), script, 1)

func loadManifest(path string) {
	raw, e := os.ReadFile(path)
	must(e)
	parseManifest(raw)
}

var embedded []byte

func parseManifest(raw []byte) {
	patches = nil
	must(json.Unmarshal(raw, &patches))
	check(len(patches) == 1209, "Manifesto incompatível com PQ2 0.14")
}

func site(host, route string) http.Handler {
	busy := make(chan bool, 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Host != host || r.URL.Path != route || (origin != "" && origin != "http://"+host) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		target := r.URL.Query().Get("dest")
		if r.Method != "POST" || (target != "zeta" && target != "azahar" && target != "art") {
			http.Error(w, "Destino inválido", 400)
			return
		}
		select {
		case busy <- true:
			defer func() { <-busy }()
		default:
			http.Error(w, "Aguarde a operação atual", 409)
			return
		}
		started := false
		err := guard(func() {
			dir := temp("", "Oficina3DS-")
			defer os.RemoveAll(dir)
			r.Body = http.MaxBytesReader(w, r.Body, limit+mb)
			m, e := r.MultipartReader()
			must(e)
			part, e := m.NextPart()
			must(e)
			defer part.Close()
			check(part.FormName() == "game", "Selecione um jogo")
			src := prepare(dir, saveInput(dir, "source", part), true)
			if target == "art" {
				payload := collectArt(src)
				w.Header().Set("Content-Type", "application/zip")
				w.Header().Set("Content-Disposition", "attachment; filename=ColetaGraficos14.zip")
				started = true
				_, e = w.Write(payload)
				must(e)
				return
			}
			mod := generate(src, dir, false, func(s string) { fmt.Println(s) })
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", "attachment; filename=PQ2-014-"+target+".zip")
			started = true
			exportZip(w, mod, target)
		})
		if err != nil {
			if started {
				panic(http.ErrAbortHandler)
			}
			http.Error(w, err.Error(), 400)
		}
	})
}

func main() {
	if e := guard(func() {
		exe, e := os.Executable()
		must(e)
		if len(embedded) > 0 {
			parseManifest(embedded)
		} else {
			loadManifest(filepath.Join(filepath.Dir(exe), "ptbr.json"))
		}
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		must(e)
		host, route := l.Addr().String(), "/"+rand.Text()
		url := "http://" + host + route
		fmt.Println("Abra no navegador e mantenha esta janela aberta", url)
		if runtime.GOOS == "windows" {
			_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		}
		s := http.Server{Handler: site(host, route), ReadHeaderTimeout: 10 * time.Second}
		must(s.Serve(l))
	}); e != nil {
		fmt.Println(e, "\nExtraia todos os arquivos juntos. Pressione Enter para sair.")
		io.ReadFull(os.Stdin, make([]byte, 1))
	}
}
