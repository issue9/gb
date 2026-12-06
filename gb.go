// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

//go:generate gomsgs extract -l=und -m -f=yaml ./
//go:generate gomsgs update -src=./locales/und.yaml -dest=./locales/zh.yaml

// Package gb 国标代码
package gb

import "github.com/issue9/localeutil"

var errInvalidFormat = localeutil.Error("invalid format")

// ErrInvalidFormat 表示格式错误
func ErrInvalidFormat() error { return errInvalidFormat }
