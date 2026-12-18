package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"sharevault/config"
	"sharevault/handlers"
	"sharevault/jobs"
	"sharevault/models"
	"sharevault/routes"
	"sharevault/services"
	"strings"
	"testing"
)

func TestVault(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set TEST_DATABASE_URL to an isolated database")
	}
	db, err := config.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	tx := db.Begin()
	defer tx.Rollback()
	gin.SetMode(gin.TestMode)
	router := routes.New(handlers.API{DB: tx, Config: config.Config{Secret: []byte(services.Token()), Dir: t.TempDir(), Limit: 32}})
	token := ""
	request := func(method, path, body string, status int) string {
		t.Helper()
		var b bytes.Buffer
		kind := "application/json"
		if path == "/files/upload" {
			w := multipart.NewWriter(&b)
			p, e := w.CreateFormFile("file", "notes.txt")
			if e != nil {
				t.Fatal(e)
			}
			p.Write([]byte(body))
			w.Close()
			kind = w.FormDataContentType()
		} else {
			b.WriteString(body)
		}
		r := httptest.NewRequest(method, "/api"+path, &b)
		r.Header.Set("Content-Type", kind)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		out := httptest.NewRecorder()
		router.ServeHTTP(out, r)
		if out.Code != status {
			t.Fatalf("%s %s got %d, want %d: %s", method, path, out.Code, status, out.Body.String())
		}
		if strings.HasSuffix(path, "/download") && status == 200 && !strings.HasPrefix(out.Header().Get("Content-Disposition"), "attachment") {
			t.Error("missing attachment header")
		}
		return out.Body.String()
	}
	getToken := func(body string) string {
		var result struct{ Token string }
		if json.Unmarshal([]byte(body), &result) != nil || result.Token == "" {
			t.Fatal("missing token")
		}
		return result.Token
	}
	creds := func() string {
		return fmt.Sprintf(`{"name":"Sam","email":"%s@example.org","password":"%s"}`, services.Token()[:16], services.Token())
	}
	request("GET", "/files", "", 401)
	user := creds()
	request("POST", "/auth/register", user, 201)
	request("POST", "/auth/login", creds(), 401)
	owner := getToken(request("POST", "/auth/login", user, 200))
	token = owner
	request("GET", "/auth/profile", "", 200)
	request("POST", "/files/upload", strings.Repeat("x", 33), 413)
	request("POST", "/files/upload", "", 400)
	var file models.File
	json.Unmarshal([]byte(request("POST", "/files/upload", "hello", 201)), &file)
	path := fmt.Sprintf("/files/%d", file.ID)
	if !strings.Contains(request("GET", "/files?q=not&type=txt", "", 200), "notes.txt") {
		t.Fatal("search")
	}
	token = getToken(request("POST", "/auth/register", creds(), 201))
	request("GET", path, "", 404)
	request("GET", path+"/download", "", 404)
	request("DELETE", path, "", 404)
	request("POST", path+"/share", `{"hours":1}`, 404)
	token = owner
	request("POST", path+"/share", `{"hours":2}`, 400)
	share := func() string { return "/share/" + getToken(request("POST", path+"/share", `{"hours":24}`, 201)) }
	old := share()
	link := share()
	request("GET", path+"/share", "", 200)
	token = ""
	request("GET", old, "", 404)
	request("GET", link, "", 200)
	if request("GET", link+"/download", "", 200) != "hello" {
		t.Fatal("contents")
	}
	token = owner
	if !strings.Contains(request("GET", "/dashboard/stats", "", 200), `"downloads":1`) {
		t.Fatal("count")
	}
	request("DELETE", path+"/share", "", 204)
	request("GET", link, "", 404)
	link = share()
	tx.Exec("UPDATE share_links SET expires_at=NOW()-interval '1 hour' WHERE file_id=?", file.ID)
	request("GET", link+"/download", "", 410)
	if err := jobs.Clean(t.Context(), tx); err != nil {
		t.Fatal(err)
	}
	request("GET", link, "", 404)
	request("GET", path+"/download", "", 200)
	link = share()
	request("DELETE", path, "", 204)
	request("GET", link, "", 404)
	request("GET", path, "", 404)
}
