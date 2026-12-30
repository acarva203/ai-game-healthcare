// Command secondopinion builds the offline game and optionally serves that
// same file on the local machine. Run it from the playable directory.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const release = "dist/Second-Opinion.html"

func main() {
	port := flag.Int("serve", 0, "serve the completed game on this loopback port")
	flag.Parse()
	log.SetFlags(0)
	if err := build(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Built", release)
	if *port != 0 {
		addr := fmt.Sprintf("127.0.0.1:%d", *port)
		fmt.Printf("Play at http://%s/   (Ctrl+C to stop)\n", addr)
		handler := http.NewServeMux()
		handler.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFile(w, r, release)
		})
		log.Fatal(http.ListenAndServe(addr, handler))
	}
}

func build() error {
	dir, err := os.MkdirTemp("", "secondopinion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	wasmPath := filepath.Join(dir, "game.wasm")
	root := runtime.GOROOT()
	cmd := exec.Command(filepath.Join(root, "bin", "go"), "build", "-trimpath", "-buildvcs=false",
		"-ldflags=-s -w", "-o", wasmPath, "./cmd/browser")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compile browser game: %w", err)
	}

	binary, err := os.ReadFile(wasmPath)
	if err != nil {
		return err
	}
	support, err := os.ReadFile(filepath.Join(root, "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	license, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return err
	}
	script, err := loader(binary, support, license)
	if err != nil {
		return err
	}

	page, err := os.ReadFile("index.html")
	if err != nil {
		return err
	}
	style, err := os.ReadFile("game.css")
	if err != nil {
		return err
	}
	standalone, err := bundle(string(page), string(style), script)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("dist", 0755); err != nil {
		return err
	}
	if err := os.WriteFile("runtime.js", []byte(script), 0644); err != nil {
		return err
	}
	return os.WriteFile(release, []byte(standalone), 0644)
}

// Keep the matching Go runtime and compressed Wasm inside the file. The
// bootstrap has no gameplay rules and makes no network requests.
func loader(binary, support, license []byte) (string, error) {
	var buf bytes.Buffer
	compressor := gzip.NewWriter(&buf)
	if _, err := compressor.Write(binary); err != nil {
		return "", err
	}
	if err := compressor.Close(); err != nil {
		return "", err
	}
	const start = `
(async () => {
  const encoded = atob("%s");
  const bytes = new Uint8Array(encoded.length);
  for (let i = 0; i < bytes.length; i++) bytes[i] = encoded.charCodeAt(i);
  const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
  const go = new Go();
  const module = await WebAssembly.instantiate(await new Response(stream).arrayBuffer(), go.importObject);
  await go.run(module.instance);
})().catch(error => {
  console.error(error);
  const status = document.getElementById("loading");
  status.hidden = false;
  status.querySelector("span").textContent = "The clinic couldn’t open. Use a browser with WebAssembly enabled.";
  status.querySelector("form").hidden = false;
});
`
	script := "/*\n" + string(license) + "\n*/\n" + string(support) + "\n" + fmt.Sprintf(start, base64.StdEncoding.EncodeToString(buf.Bytes()))
	return script, nil
}

var imageSources = regexp.MustCompile(`src="(assets/[\w.-]+)"`)

func bundle(page, style, script string) (string, error) {
	const cssTag = `<link rel="stylesheet" href="game.css">`
	const scriptTag = `<script src="runtime.js"></script>`
	if strings.Count(page, cssTag) != 1 || strings.Count(page, scriptTag) != 1 {
		return "", fmt.Errorf("expected game.css and runtime.js in index.html")
	}
	if strings.Contains(strings.ToLower(script), "</script") || strings.Contains(strings.ToLower(style), "</style") {
		return "", fmt.Errorf("unexpected closing tag in inline source")
	}
	for _, match := range imageSources.FindAllStringSubmatch(page, -1) {
		img, err := os.ReadFile(match[1])
		if err != nil {
			return "", err
		}
		kind := http.DetectContentType(img)
		if !strings.HasPrefix(kind, "image/") {
			return "", fmt.Errorf("invalid artwork %s", match[1])
		}
		src := `src="data:` + kind + ";base64," + base64.StdEncoding.EncodeToString(img) + `"`
		page = strings.ReplaceAll(page, match[0], src)
	}
	page = strings.Replace(page, cssTag, "<style>\n"+style+"\n</style>", 1)
	return strings.Replace(page, scriptTag, "<script>\n"+script+"\n</script>", 1), nil
}
