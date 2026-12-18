package services

import (
	"archive/zip"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func Token() string { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

var formats = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".pdf": "application/pdf", ".txt": "text/plain", ".zip": "application/zip", ".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document"}

func Validate(name string, f *os.File, size int64) string {
	if size == 0 || len(name) > 255 || !utf8.ValidString(name) || strings.ContainsAny(name, "/\\:") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(name))
	expected := formats[ext]
	buf := make([]byte, 512)
	n, _ := f.ReadAt(buf, 0)
	detected, _, _ := strings.Cut(http.DetectContentType(buf[:n]), ";")
	if ext == ".docx" || ext == ".zip" {
		archive, err := zip.NewReader(f, size)
		if err != nil {
			return ""
		}
		if ext == ".docx" {
			if _, err := archive.Open("word/document.xml"); err != nil {
				return ""
			}
		}
	} else if detected != expected {
		return ""
	}
	return expected
}
func Stream(w http.ResponseWriter, f *os.File, size int64) bool {
	n, err := io.CopyN(w, f, size)
	return err == nil && n == size
}
