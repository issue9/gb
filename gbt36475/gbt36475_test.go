// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package gbt36475

import (
	"strings"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestAll(t *testing.T) {
	a := assert.New(t, false)

	count := 0
	for range All(0) {
		count++
	}
	a.Equal(count, len(codes))

	for k := range All(1) {
		a.True(strings.HasSuffix(k, "000000"))
	}
	for k := range All(2) {
		a.True(strings.HasSuffix(k, "0000") && !strings.HasSuffix(k, "000000"))
	}
	for k := range All(3) {
		a.True(strings.HasSuffix(k, "00") && !strings.HasSuffix(k, "0000"))
	}

	a.PanicString(func() { All(4) }, "无效的 level 参数")
}

func TestParent(t *testing.T) {
	a := assert.New(t, false)
	a.Equal(Parent("A010101"), "A010100").
		Equal(Parent("A010100"), "A010000").
		Equal(Parent("A010000"), "A000000").
		Equal(Parent("A000000"), "0000000")
	a.PanicString(func() {
		Parent("invalid")
	}, "无效的代码")
}

func TestGetAndIsValid(t *testing.T) {
	a := assert.New(t, false)
	a.Equal(Get("A010101"), "服务器操作系统").
		Empty(Get("invalid")).
		True(IsValid("A010101")).
		False(IsValid("invalid"))
}
