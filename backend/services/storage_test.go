package services

import (
	"os"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString("hello")
	for _, name := range []string{"../bad.txt", "bad.exe", "fake.png", "fake.zip", "fake.pdf", "bad\\file.txt"} {
		if Validate(name, f, 5) != "" {
			t.Error(name)
		}
	}
	if Validate("hello.TXT", f, 5) != "text/plain" || Validate("empty.txt", f, 0) != "" {
		t.Fatal("text validation")
	}
	if len(Token()) != 64 || strings.EqualFold(Token(), Token()) {
		t.Fatal("token generation")
	}
}
