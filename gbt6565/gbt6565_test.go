// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package gbt6565

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestClasses(t *testing.T) {
	a := assert.New(t, false)
	for k, v := range classes {
		a.Length(k, 5).NotEmpty(v)
	}
}
