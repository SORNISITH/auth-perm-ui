// Demo of auth-perm-ui: go run ./example, then open http://127.0.0.1:8088
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"sync"

	authpermui "github.com/SORNISITH/auth-perm-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var mu sync.Mutex
	roles := []gin.H{
		{"name": "root", "description": "Full access", "permissions": []gin.H{{"object": "*", "action": "*"}}},
		{"name": "admin", "description": "Manage users", "permissions": []gin.H{{"object": "perm", "action": "manage"}}},
		{"name": "editor", "description": "Edit content", "permissions": []gin.H{{"object": "posts", "action": "write"}}},
	}
	users := []gin.H{
		{"id": "u1", "email": "root@example.com", "username": "root", "roles": []string{"root"}},
		{"id": "u2", "email": "dara@example.com", "username": "dara", "roles": []string{"editor"}},
	}

	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})

	api := r.Group("/api/perm")
	api.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{"id": "u1", "email": "root@example.com"},
			"root": true, "manage": true,
			"builtin": []string{"root", "admin"}, "protected": []string{"root"},
		})
	})
	api.GET("/roles", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"roles": roles})
	})
	api.GET("/users", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"users": users})
	})
	api.POST("/roles", func(c *gin.Context) {
		var in gin.H
		if err := c.ShouldBindJSON(&in); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		mu.Lock()
		roles = append(roles, in)
		mu.Unlock()
		c.JSON(http.StatusCreated, in)
	})
	api.POST("/users/:id/roles", func(c *gin.Context) {
		var in struct {
			Role string `json:"role"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		mu.Lock()
		for i := range users {
			if users[i]["id"] == c.Param("id") {
				rs := users[i]["roles"].([]string)
				users[i]["roles"] = append(rs, in.Role)
			}
		}
		mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	check(authpermui.New(authpermui.Config{Router: r, Prefix: "/admin/roles", API: "/api/perm"}).Init())
	check(r.Run("127.0.0.1:8088"))
}
