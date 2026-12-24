// Package authpermui:
//
//	ui := authpermui.New(authpermui.Config{Router: r, API: "/api/perm"})
//	err := ui.Init()
//
// Routes: GET /admin/roles  GET /admin/roles/:file
// In auth-perm: authperm.Config{UI: authpermui.New(authpermui.Config{Theme: "dark"})}
// Custom: Config{Prefix: "/staff", Title: "Staff", CSS: "perm-manager{--pm-primary:#0a7}"}
package authpermui

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

var pageTemplate = template.Must(template.ParseFS(webFS, "web/page.html"))

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter // not needed with authperm.Config{UI: ui}
	// Prefix: "/admin/roles" (default)
	Prefix string
	// API: "/api/perm" (default) -> routes of the permission module
	API string
	// LoginURL: "/auth/login" -> sign-in link
	LoginURL string
	// RefreshURL: "/auth/api/refresh" -> renews an expired session
	RefreshURL string
	// Title: "Users & roles" (default) -> browser tab
	Title string
	// Theme: "auto" (default) | "light" | "dark"
	Theme string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
	// CSS: "perm-manager{--pm-primary:#0a7}" -> added to the page
	CSS string
}

// Host [Public]: paths from the permission module; used for empty Config fields.
type Host struct {
	Prefix, API, LoginURL, RefreshURL string
}

// Module [Public]: page to manage users and roles.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module { return &Module{config: config} }

// Init [Public]: mounts the page.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("auth-perm-ui: Router is required")
	}
	return m.Mount(m.config.Router, Host{})
}

// Mount [Public]: mounts the page with the paths of the permission module.
func (m *Module) Mount(router gin.IRouter, host Host) error {
	c := m.settings(host)
	if c.Theme != "auto" && c.Theme != "light" && c.Theme != "dark" {
		return fmt.Errorf("auth-perm-ui: unknown Theme %q", c.Theme)
	}
	if !(c.Scale >= 0.5 && c.Scale <= 3) {
		return errors.New("auth-perm-ui: Scale must be 0.5 to 3")
	}
	router.GET(c.Prefix, page(c, basePath(router)))
	router.GET(c.Prefix+"/:file", serveFile)
	return nil
}

// Page [Public]: returns the page handler without mounting it.
func (m *Module) Page(host Host) gin.HandlerFunc { return page(m.settings(host), "") }

// page [Private]: returns the page handler for a router with this base address.
func page(c Config, base string) gin.HandlerFunc {
	return func(g *gin.Context) {
		var page bytes.Buffer
		if err := pageTemplate.Execute(&page, struct {
			Config
			CSS  template.CSS
			Base string
		}{c, template.CSS(c.CSS), base + c.Prefix}); err != nil {
			_ = g.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		g.Data(http.StatusOK, "text/html; charset=utf-8", page.Bytes())
	}
}

// settings [Private]: fills empty Config fields from the host, then with defaults.
func (m *Module) settings(host Host) Config {
	c := m.config
	for _, f := range []struct {
		field          *string
		host, fallback string
	}{
		{&c.Prefix, host.Prefix, "/admin/roles"},
		{&c.API, host.API, "/api/perm"},
		{&c.LoginURL, host.LoginURL, ""},
		{&c.RefreshURL, host.RefreshURL, ""},
		{&c.Title, "", "Users & roles"},
		{&c.Theme, "", "auto"},
	} {
		if *f.field == "" {
			*f.field = f.host
		}
		if *f.field == "" {
			*f.field = f.fallback
		}
	}
	if c.Scale == 0 {
		c.Scale = 1.5
	}
	c.Prefix = strings.TrimRight(c.Prefix, "/")
	return c
}

// serveFile [Route]: GET /admin/roles/:file
func serveFile(c *gin.Context) {
	switch name := c.Param("file"); name {
	case "perm-manager.js", "perm-manager.css", "page.css":
		c.Header("Cache-Control", "no-cache")
		c.FileFromFS("web/"+name, http.FS(webFS))
	default:
		c.Status(http.StatusNotFound)
	}
}

// basePath [Private]: returns the address of a router group, "" for the main router.
func basePath(router gin.IRouter) string {
	if group, ok := router.(interface{ BasePath() string }); ok {
		return strings.TrimRight(group.BasePath(), "/")
	}
	return ""
}
