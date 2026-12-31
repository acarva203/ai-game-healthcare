package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"os"
	"strings"
	"testing"
)

func TestStandaloneBundle(t *testing.T) {
	page, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	style, err := os.ReadFile("game.css")
	if err != nil {
		t.Fatal(err)
	}
	fakeBinary := []byte("\x00asm\x01\x00\x00\x00")
	script, err := loader(fakeBinary, []byte("/* runtime */"), []byte("Go license"))
	if err != nil {
		t.Fatal(err)
	}
	document, err := bundle(string(page), string(style), script)
	if err != nil {
		t.Fatal(err)
	}

	for _, dependency := range []string{`src="assets/`, `<script src=`, `href="game.css"`} {
		if strings.Contains(document, dependency) {
			t.Errorf("standalone file still requires %q", dependency)
		}
	}
	if !strings.Contains(document, script) || !strings.Contains(document, string(style)) {
		t.Fatal("missing script or stylesheet")
	}
	for _, control := range []string{`id="panel"`, `id="storage-note"`, "Try again", `status.querySelector("form").hidden = false`} {
		if !strings.Contains(document, control) {
			t.Fatalf("missing recovery or pause control %q", control)
		}
	}
	artwork := []string{"assets/landing.png", "assets/desk.png", "assets/exam-room.png", "assets/nora.jpg", "assets/eli.jpg", "assets/mina.jpg", "assets/dev.jpg", "assets/luis.jpg"}
	if strings.Count(document, `src="data:image/`) != len(artwork) {
		t.Fatal("expected the landing page, desk, exam room and five stock portraits")
	}
	for _, path := range artwork {
		img, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(document, base64.StdEncoding.EncodeToString(img)) {
			t.Errorf("missing embedded image %s", path)
		}
	}
	_, tail, ok := strings.Cut(document, `atob("`)
	if !ok {
		t.Fatal("missing encoded WebAssembly")
	}
	encoded, _, ok := strings.Cut(tail, `")`)
	if !ok {
		t.Fatal("invalid payload")
	}
	compressed, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	decoded, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(decoded, fakeBinary) {
		t.Fatalf("WebAssembly didn't survive packaging: %v", err)
	}
}
