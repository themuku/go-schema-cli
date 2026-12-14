package templates

import "embed"

// FS holds all embedded project and infrastructure templates.
//
//go:embed all:common all:nestjs all:express all:go all:spring-boot
var FS embed.FS
