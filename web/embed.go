package web

import "embed"

// Files 内嵌的前端静态资源
//
//go:embed index.html
var Files embed.FS
