// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package gb11643

import (
	"math"
	"testing"

	"github.com/issue9/assert/v6"
)

// 计算各个数值位对应的系数值。
func getWeight() []int {
	l := 17
	ret := make([]int, 17)
	for i := range l {
		k := int(math.Pow(2, float64((l - i)))) // k值足够大，不能用byte保存
		ret[i] = k % 11
	}
	return ret
}

func TestGetWeight(t *testing.T) {
	assert.New(t, false).Equal(gb11643Weight, getWeight())
}

func TestIsValid(t *testing.T) {
	a := assert.New(t, false)

	// 网上扒来的身份证，不与现实中的对应。
	a.True(IsValid([]byte("350303199002033073"))).
		True(IsValid([]byte("331122197905116239"))).
		True(IsValid([]byte("513330199111066159"))).
		True(IsValid([]byte("110101200002297711"))). // 闰年
		True(IsValid([]byte("33050219880702447x"))).
		True(IsValid([]byte("33050219880702447X"))).
		True(IsValid([]byte("350321096003237001"))) // 妈祖

	// 防止 IsValid 修改传入的值
	val := []byte("33050219880702447x")
	IsValid(val)
	a.Equal(val, []byte("33050219880702447x"))

	a.False(IsValid([]byte("111111111111111111"))).
		False(IsValid([]byte("330502198807024471"))). // 最后一位不正确
		False(IsValid([]byte("330502198870024471"))). // 日期不正确
		False(IsValid([]byte("330502198807324471"))). // 日期不正确
		False(IsValid([]byte("A30000199001010015"))).
		False(IsValid([]byte("1101011990020330a9"))).
		False(IsValid([]byte("330502+12301010017"))).
		False(IsValid([]byte("3305028807024411"))).  // 16 位
		False(IsValid([]byte("3305021988070244y1"))) // 非法字符
}
