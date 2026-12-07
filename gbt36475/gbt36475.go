// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

// Package gbt36475 GB/T 36475-2026 软件产品分类代码
package gbt36475

import (
	"iter"
	"strings"
)

// All 遍历所有代码
//
// level 返回的级别，可以有以下几个值：
//   - 0 表示所有；
//   - 1 表示一级分类，即尾部是 6 个 0 的项；
//   - 2 表示二级分类，即尾部是 4 个 0 的项；
//   - 3 表示三级分类，即尾部是 2 个 0 的项；
func All(level int) iter.Seq2[string, string] {
	switch level {
	case 0:
		return func(yield func(string, string) bool) {
			for k, v := range codes {
				if !yield(k, v) {
					break
				}
			}
		}
	case 1:
		return func(yield func(string, string) bool) {
			for k, v := range codes {
				if !strings.HasSuffix(k, "000000") {
					continue
				}
				if !yield(k, v) {
					break
				}
			}
		}
	case 2:
		return func(yield func(string, string) bool) {
			for k, v := range codes {
				if !strings.HasSuffix(k, "0000") || strings.HasSuffix(k, "000000") {
					continue
				}
				if !yield(k, v) {
					break
				}
			}
		}
	case 3:
		return func(yield func(string, string) bool) {
			for k, v := range codes {
				if !strings.HasSuffix(k, "00") || strings.HasSuffix(k, "0000") {
					continue
				}

				if !yield(k, v) {
					break
				}
			}
		}
	default:
		panic("无效的 level 参数")
	}
}

// Parent 返回 code 的父级分类
func Parent(code string) string {
	if !IsValid(code) {
		panic("无效的代码")
	}

	switch {
	case !strings.HasSuffix(code, "00"):
		return code[:5] + "00"
	case !strings.HasSuffix(code, "0000"):
		return code[:3] + "0000"
	case !strings.HasSuffix(code, "000000"):
		return code[:1] + "000000"
	default:
		return "0000000"
	}
}

// Get 获取指定代码表示的名称
func Get(code string) string { return codes[code] }

// IsValid 验证数据的正确性
func IsValid(code string) bool {
	_, ok := codes[code]
	return ok
}
