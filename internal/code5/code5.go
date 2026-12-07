// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package code5 提供对长度为 5 且包含上下级关系的代码处理
package code5

import (
	"iter"
	"strings"
)

// Code5 表示长度为 5 且包含上下级关系的代码
//
// 一级为 1 位，二级为 2 位，三级为 2 位
type Code5 map[string]string

// All 遍历所有代码
//
// level 返回的级别，可以有以下几个值：
//   - 0 表示所有；
//   - 1 表示一级分类；
//   - 2 表示二级分类；
func (c Code5) All(level int) iter.Seq2[string, string] {
	switch level {
	case 0:
		return func(yield func(string, string) bool) {
			for k, v := range c {
				if !yield(k, v) {
					break
				}
			}
		}
	case 1:
		return func(yield func(string, string) bool) {
			for k, v := range c {
				if !strings.HasSuffix(k, "0000") {
					continue
				}

				if !yield(k, v) {
					break
				}
			}
		}
	case 2:
		return func(yield func(string, string) bool) {
			for k, v := range c {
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
func (c Code5) Parent(code string) string {
	if !c.IsValid(code) {
		panic("无效的代码")
	}

	switch {
	case code[3:] != "00":
		return code[:3] + "00"
	case code[1:] != "0000":
		return code[:1] + "0000"
	default:
		return "00000"
	}
}

// Get 获取指定代码表示的包装分类代码
func (c Code5) Get(code string) string { return c[code] }

// IsValid 验证数据的正确性
func (c Code5) IsValid(code string) bool {
	_, found := c[code]
	return found
}
