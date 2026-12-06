// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package gb3304 GB3304-1991 民族代码
package gb3304

import (
	"iter"
	"slices"
)

var nations = []*Nation{
	{roman: "Achang", alpha: "AC", name: "阿昌族", numeric: "39"},
	{roman: "Bai", alpha: "BA", name: "白族", numeric: "14"},
	{roman: "Blang", alpha: "BL", name: "布朗族", numeric: "34"},
	{roman: "Bonan", alpha: "BN", name: "保安族", numeric: "47"},
	{roman: "Buyei", alpha: "BY", name: "布依族", numeric: "09"},
	{roman: "Chosen", alpha: "CS", name: "朝鲜族", numeric: "10"},
	{roman: "Dai", alpha: "DA", name: "傣族", numeric: "18"},
	{roman: "Daur", alpha: "DU", name: "达斡尔族", numeric: "31"},
	{roman: "Deang", alpha: "DE", name: "德昂族", numeric: "46"},
	{roman: "Derung", alpha: "DR", name: "独龙族", numeric: "51"},
	{roman: "Dong", alpha: "DO", name: "侗族", numeric: "12"},
	{roman: "Dongxiang", alpha: "DX", name: "东乡族", numeric: "26"},
	{roman: "Ewenki", alpha: "EW", name: "鄂温克族", numeric: "45"},
	{roman: "Gaoshan", alpha: "GS", name: "高山族", numeric: "23"},
	{roman: "Gelao", alpha: "GL", name: "仡佬族", numeric: "37"},
	{roman: "Gin", alpha: "GI", name: "京族", numeric: "49"},
	{roman: "Han", alpha: "HA", name: "汉族", numeric: "01"},
	{roman: "Hani", alpha: "HN", name: "哈尼族", numeric: "16"},
	{roman: "Hezhen", alpha: "HZ", name: "赫哲族", numeric: "53"},
	{roman: "Hui", alpha: "HU", name: "回族", numeric: "03"},
	{roman: "Jingpo", alpha: "JP", name: "景颇族", numeric: "28"},
	{roman: "Jino", alpha: "JN", name: "基诺族", numeric: "56"},
	{roman: "Kazak", alpha: "KZ", name: "哈萨克族", numeric: "17"},
	{roman: "Kirgiz", alpha: "KG", name: "柯尔克孜族", numeric: "29"},
	{roman: "Lahu", alpha: "LH", name: "拉祜族", numeric: "24"},
	{roman: "Lhoba", alpha: "LB", name: "珞巴族", numeric: "55"},
	{roman: "Li", alpha: "LI", name: "黎族", numeric: "19"},
	{roman: "Lisu", alpha: "LS", name: "傈僳族", numeric: "20"},
	{roman: "Man", alpha: "MA", name: "满族", numeric: "11"},
	{roman: "Maonan", alpha: "MN", name: "毛南族", numeric: "36"},
	{roman: "Miao", alpha: "MH", name: "苗族", numeric: "06"},
	{roman: "Monba", alpha: "MB", name: "门巴族", numeric: "54"},
	{roman: "Mongol", alpha: "MG", name: "蒙古族", numeric: "02"},
	{roman: "Mulao", alpha: "ML", name: "仫佬族", numeric: "32"},
	{roman: "Naxi", alpha: "NX", name: "纳西族", numeric: "27"},
	{roman: "Nu", alpha: "NU", name: "怒族", numeric: "42"},
	{roman: "Oroqen", alpha: "OR", name: "鄂伦春族", numeric: "52"},
	{roman: "Pumi", alpha: "PM", name: "普米族", numeric: "40"},
	{roman: "Qiang", alpha: "QI", name: "羌族", numeric: "33"},
	{roman: "Russ", alpha: "RS", name: "俄罗斯族", numeric: "44"},
	{roman: "Salar", alpha: "SL", name: "撒拉族", numeric: "35"},
	{roman: "She", alpha: "SH", name: "畲族", numeric: "22"},
	{roman: "Sui", alpha: "SU", name: "水族", numeric: "25"},
	{roman: "Tajik", alpha: "TA", name: "塔吉克族", numeric: "41"},
	{roman: "Tatar", alpha: "TT", name: "塔塔尔族", numeric: "50"},
	{roman: "Tu", alpha: "TU", name: "土族", numeric: "30"},
	{roman: "Tujia", alpha: "TJ", name: "土家族", numeric: "15"},
	{roman: "Uygur", alpha: "UG", name: "维吾尔族", numeric: "05"},
	{roman: "Uzbek", alpha: "UZ", name: "乌孜别克族", numeric: "43"},
	{roman: "Va", alpha: "VA", name: "佤族", numeric: "21"},
	{roman: "Xibe", alpha: "XB", name: "锡伯族", numeric: "38"},
	{roman: "Yao", alpha: "YA", name: "瑶族", numeric: "13"},
	{roman: "Yi", alpha: "YI", name: "彝族", numeric: "07"},
	{roman: "Yugur", alpha: "YG", name: "裕固族", numeric: "48"},
	{roman: "Zang", alpha: "ZA", name: "藏族", numeric: "04"},
	{roman: "Zhuang", alpha: "ZH", name: "壮族", numeric: "08"},
}

// Nation 民族信息
type Nation struct {
	roman   string
	alpha   string
	name    string
	numeric string
}

// Roman 罗马字母表示
func (n *Nation) Roman() string { return n.roman }

// Alpha 字母表示
func (n *Nation) Alpha() string { return n.alpha }

// Name 民族名称
func (n *Nation) Name() string { return n.name }

// Numeric 数字表示
func (n *Nation) Numeric() string { return n.numeric }

// All 遍历所有民族信息
func All() iter.Seq[*Nation] {
	return func(yield func(*Nation) bool) {
		for _, nation := range nations {
			if !yield(nation) {
				return
			}
		}
	}
}

// Get 通过 Roman、Alpha、Name、Numeric 等任意字段获取民族信息
func Get(v string) *Nation {
	if GetByRoman(v) != nil {
		return GetByRoman(v)
	}

	if GetByAlpha(v) != nil {
		return GetByAlpha(v)
	}

	if GetByName(v) != nil {
		return GetByName(v)
	}

	return GetByNumeric(v)
}

// GetByRoman 通过罗马字母获取民族信息
func GetByRoman(v string) *Nation {
	return getValue(func(n *Nation) bool { return n.roman == v })
}

// GetByAlpha 通过字母表示获取民族信息
func GetByAlpha(v string) *Nation {
	return getValue(func(n *Nation) bool { return n.alpha == v })
}

// GetByName 通过民族名称获取民族信息
func GetByName(v string) *Nation {
	return getValue(func(n *Nation) bool { return n.name == v })
}

// GetByNumeric 通过数字表示获取民族信息
func GetByNumeric(v string) *Nation {
	return getValue(func(n *Nation) bool { return n.numeric == v })
}

func getValue(comp func(*Nation) bool) *Nation {
	if index := slices.IndexFunc(nations, comp); index >= 0 {
		return nations[index]
	}
	return nil
}

// IsValid 判断 v 是否是一个有效的民族信息字段
func IsValid(v string) bool {
	return IsValidRoman(v) || IsValidAlpha(v) || IsValidName(v) || IsValidNumeric(v)
}

func IsValidRoman(v string) bool {
	return isExists(func(n *Nation) bool { return n.roman == v })
}

func IsValidAlpha(v string) bool {
	return isExists(func(n *Nation) bool { return n.alpha == v })
}

func IsValidName(v string) bool {
	return isExists(func(n *Nation) bool { return n.name == v })
}

func IsValidNumeric(v string) bool {
	return isExists(func(n *Nation) bool { return n.numeric == v })
}

func isExists(comp func(*Nation) bool) bool { return slices.ContainsFunc(nations, comp) }
