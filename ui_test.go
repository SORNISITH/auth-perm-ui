package authpermui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	alone, mounted, custom := gin.New(), gin.New(), gin.New()
	if err := New(Config{Router: alone}).Init(); err != nil {
		t.Fatal(err)
	}
	host := Host{Prefix: "/p/ui", API: "/p", LoginURL: "/in", RefreshURL: "/again"}
	if err := New(Config{}).Mount(mounted, host); err != nil {
		t.Fatal(err)
	}
	if err := New(Config{Prefix: "/staff/", Title: "<b>Staff", Theme: "dark", Scale: 1.25, CSS: "perm-manager{--pm-primary:#0a7}"}).Mount(custom, host); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		router *gin.Engine
		path   string
		code   int
		texts  []string
	}{
		{alone, "/admin/roles", 200, []string{`api="/api/perm"`, `theme="auto"`, `--scale:1.5"`, `src="/admin/roles/perm-manager.js"`, "Users &amp; roles"}},
		{alone, "/admin/roles/perm-manager.js", 200, []string{"customElements"}},
		{alone, "/admin/roles/page.html", 404, nil},
		{mounted, "/p/ui", 200, []string{`api="/p"`, `login="/in"`, `refresh="/again"`, `src="/p/ui/perm-manager.js"`}},
		{custom, "/staff", 200, []string{"&lt;b&gt;Staff", `api="/p"`, `data-theme="dark"`, `--scale:1.25"`, "--pm-primary:#0a7", `href="/staff/page.css"`}},
		{custom, "/staff/page.css", 200, []string{"data-theme=dark"}},
	} {
		w := httptest.NewRecorder()
		c.router.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		if w.Code != c.code {
			t.Errorf("%s = %d", c.path, w.Code)
		}
		for _, text := range c.texts {
			if !strings.Contains(w.Body.String(), text) {
				t.Errorf("%s: missing %s", c.path, text)
			}
		}
	}
	if New(Config{}).Init() == nil || New(Config{Router: gin.New(), Theme: "pink"}).Init() == nil || New(Config{Router: gin.New(), Scale: 9}).Init() == nil {
		t.Error("a wrong Config gives no error")
	}
}
