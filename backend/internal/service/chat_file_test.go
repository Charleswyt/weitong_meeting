package service

import "testing"

func TestClassifyChatFile(t *testing.T) {
	pdf := []byte("%PDF-1.7\n")
	name, mime, ok := classifyChatFile("目录/周报.pdf", "file", pdf)
	if !ok || name != "周报.pdf" || mime != "application/pdf" {
		t.Fatalf("pdf: name=%q mime=%q ok=%v", name, mime, ok)
	}
	if _, _, ok := classifyChatFile("a.html", "file", []byte("<html><script>")); ok {
		t.Fatal("html should be rejected")
	}
	if _, _, ok := classifyChatFile("a.exe", "file", []byte("MZ\x90\x00")); ok {
		t.Fatal("exe should be rejected")
	}
	webm := []byte{0x1a, 0x45, 0xdf, 0xa3, 0x01}
	if _, mime, ok := classifyChatFile("x", "voice", webm); !ok || mime != "audio/webm" {
		t.Fatalf("voice webm mime=%q ok=%v", mime, ok)
	}
	if _, _, ok := classifyChatFile("x", "voice", pdf); ok {
		t.Fatal("pdf is not a voice clip")
	}
}
