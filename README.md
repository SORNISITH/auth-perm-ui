# auth-perm-ui: Users and roles page for Go

**[Example](https://sornisith.github.io/example/auth-perm-ui)**

A ready page to manage users, roles and permissions. It talks to the API of `auth-perm`, or to any module with the same routes. Use it alone in a Gin app or give it to `auth-perm`.

![auth-perm-ui](screenshot.png)

## Configuration

```go
err := authpermui.New(authpermui.Config{
	Router:   router,
	API:      "/api/perm",
	LoginURL: "/auth/login",
}).Init()
```

With `auth-perm`:

```go
ui := authpermui.New(authpermui.Config{Prefix: "/admin/roles", Theme: "dark"})
err := authperm.New(authperm.Config{Router: router, Auth: auth, DB: db, UI: ui}).Init()
```

### `authpermui.Config`

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | needed for `Init`, not with `authperm.Config{UI: ui}` |
| `Prefix` | `string` | `"/admin/roles"`; in `auth-perm`: `"/api/perm/ui"` |
| `API` | `string` | `"/api/perm"` |
| `LoginURL` | `string` | none; in `auth-perm`: its login page |
| `RefreshURL` | `string` | none; in `auth-perm`: its refresh route |
| `Title` | `string` | `"Users & roles"` (browser tab) |
| `Theme` | `string` | `"auto"`, `"light"`, `"dark"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |
| `CSS` | `string` | none; added to the page |

## Custom

```go
authpermui.Config{
	Title: "Staff",
	CSS:   "perm-manager{--pm-primary:#0a7;--pm-radius:8px}",
}
```

Inside your own page:

```html
<perm-manager api="/api/perm" login="/auth/login" refresh="/auth/api/refresh" tab="users"></perm-manager>
<script type="module" src="/admin/roles/perm-manager.js"></script>
```

| Attribute | Default |
| --- | --- |
| `api` | script folder parent |
| `login` | `Config.LoginURL` on the page, none in the component |
| `refresh` | `Config.RefreshURL` on the page, none in the component |
| `tab` | `users` \| `roles` |
| `theme` | `auto` \| `light` \| `dark` |

CSS values:

```css
perm-manager { --pm-primary: #0969da; --pm-accent: #0969da; --pm-radius: 4px; --pm-font: Inter, sans-serif; }
/* --pm-bg --pm-subtle --pm-hover --pm-selected --pm-text --pm-muted --pm-border --pm-danger */
```

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
authpermui.Config{CSS: themeui.Dracula.CSS()}   // only this one
```

## API

- `authpermui.New(config Config) *Module`
- `(m *Module) Init() error`
- `(m *Module) Mount(router gin.IRouter, host Host) error`
- `(m *Module) Page(host Host) gin.HandlerFunc`
- `authpermui.Host`: `Prefix`, `API`, `LoginURL`, `RefreshURL`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/admin/roles` | page |
| `GET` | `/admin/roles/perm-manager.js` | component |
| `GET` | `/admin/roles/perm-manager.css` `/admin/roles/page.css` | styles |

## Features

- **Users**: search, role filter, add, edit, reset password, remove, role dropdown per row, bulk select (add role, remove role, remove users).
- **Roles**: list, create, delete, permission table (object × action), members add/remove.
- The page has no secrets: the API checks every request.
