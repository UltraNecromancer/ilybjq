// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
// Package skills holds the agent skill that ships inside the binary.
package skills

import _ "embed"

// Cuwan is skills/cuwan/SKILL.md. `cuwan guide install` writes it.
//
//go:embed cuwan/SKILL.md
var Cuwan string
