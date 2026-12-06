// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

package code5

import (
	"maps"
	"strings"
	"testing"

	"github.com/issue9/assert/v6"
)

var codes = Code5{
	"10000": "快递封套",
	"10100": "纸质封套",
	"10101": "涂布白纸板封套",
	"10102": "牛皮纸封套",
	"10199": "其它纸质封套",
	"10200": "可循环封套",
	"10201": "聚碳酸酯（PC）可循环封套",
	"10202": "聚酯（PET）可循环封套",
	"10299": "其它可循环封套",
	"19900": "其它快递封套",
	"20000": "快递包装箱",
}

func TestCode5_All(t *testing.T) {
	a := assert.New(t, false)

	a.Length(maps.Collect(codes.All(0)), len(codes))

	for k := range codes.All(1) {
		a.True(strings.HasSuffix(k, "0000"))
	}

	for k := range codes.All(2) {
		a.True(strings.HasSuffix(k, "00") && k[1:3] != "00")
	}

	a.PanicString(func() {
		codes.All(3)
	}, "无效的 level 参数")
}

func TestCode5_IsValid(t *testing.T) {
	a := assert.New(t, false)
	a.True(codes.IsValid("10000")).
		False(codes.IsValid("90000"))
}

func TestCode5_Get(t *testing.T) {
	a := assert.New(t, false)
	a.Equal(codes.Get("10000"), "快递封套").
		Equal(codes.Get("10202"), "聚酯（PET）可循环封套").
		Empty(codes.Get("90000"))
}

func TestCode5_Parent(t *testing.T) {
	a := assert.New(t, false)
	a.Equal(codes.Parent("10202"), "10200").
		Equal(codes.Parent("10200"), "10000").
		Equal(codes.Parent("10000"), "00000")
}
