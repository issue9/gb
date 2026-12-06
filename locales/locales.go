// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package locales 本地化支持
package locales

import "embed"

//go:embed *.yaml
var Locales embed.FS
