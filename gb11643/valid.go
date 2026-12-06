// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package gb11643

import "strconv"

var (
	// 校验位对应的规则。
	gb11643Map = []byte{'1', '0', 'x', '9', '8', '7', '6', '5', '4', '3', '2'}

	// 前 17 位号码对应的权值，为一个固定数组。可由 gb11643_test.getWeight() 计算得到。
	gb11643Weight = []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

	// 每个月的日期最大值
	dayBounds = []int{
		0, // 放弃 0
		31, 28, 31, 30, 31, 30 /**/, 31, 31, 30, 31, 30, 31,
	}
)

// IsValid 判断一个身份证是否符合 gb11643 标准
func IsValid(val []byte) bool {
	if len(val) != 18 {
		return false
	}

	// 保证区域都是数字
	for _, v := range val[:6] {
		if v < '0' || v > '9' {
			return false
		}
	}

	// 年分
	year, err := strconv.Atoi(string(val[6:10]))
	if err != nil || year <= 0 {
		// 只要 4 位数的年份都应该是有效的，比如妈祖的身份证号码。
		return false
	}

	// 月份
	month, err := strconv.Atoi(string(val[10:12]))
	if (err != nil) || (month < 1 || month > 12) {
		return false
	}

	// 日期
	maxDay := dayBounds[month]
	if month == 2 && (year%400 == 0 || (year%4 == 0 && year%100 != 0)) {
		maxDay = 29
	}
	if day, err := strconv.Atoi(string(val[12:14])); (err != nil) || (day < 1 || day > maxDay) {
		return false
	}

	// 15,16,17 位都应该是数值
	for _, v := range val[14:17] {
		if v < '0' || v > '9' {
			return false
		}
	}

	sum := 0
	for i := range 17 {
		sum += (gb11643Weight[i] * int((val[i] - '0')))
	}

	rslt := val[17] // 复制而不是直接使用 val[17]，防止直接修改 val[17] 的值
	if rslt == 'X' {
		rslt = 'x'
	}
	return gb11643Map[sum%11] == rslt
}
