// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package gbt36309

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestCodes(t *testing.T) {
	a := assert.New(t, false)
	for k, v := range codes {
		a.Length(k, 5).NotEmpty(v)
	}
}
