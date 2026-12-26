package impl

/*
Copyright 2026 Shane & Contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import (
	"testing"

	"github.com/Bugs5382/golic/internal"
	"github.com/stretchr/testify/assert"
)

const holder = "2026 Example Co."

func TestBuiltinProprietaryLicense(t *testing.T) {
	got, modified := runWith(t, internal.LicenseInject, "proprietary", holder, "", map[string]string{"a.go": "package a\n"})

	assert.Equal(t, 1, modified)
	assert.Contains(t, got["a.go"], "Copyright 2026 Example Co.\nAll rights reserved.\nSPDX-License-Identifier: Proprietary\n")
}

func TestLocalProprietaryWordingWinsOverBuiltin(t *testing.T) {
	local := "golic:\n  licenses:\n    proprietary: |\n      Copyright {{copyright}}\n      Property of Example Co.\n"

	got, _ := runWith(t, internal.LicenseInject, "proprietary", holder, local, map[string]string{"a.go": "package a\n"})

	assert.Contains(t, got["a.go"], "Property of Example Co.")
	assert.NotContains(t, got["a.go"], "SPDX-License-Identifier: Proprietary")
}

// A project moving off its own header keeps the old wording under another name,
// replaces with the built-in, then deletes that entry.
func TestReplaceMovesCustomHeaderToBuiltin(t *testing.T) {
	local := "golic:\n  licenses:\n    old: |\n      Copyright {{copyright}}\n      SPDX-License-Identifier: Proprietary\n"
	old := "package a\n\n/*\nCopyright 2025 Example Co.\nSPDX-License-Identifier: Proprietary\n*/\n"

	got, modified := runWith(t, internal.LicenseReplace, "proprietary", holder, local, map[string]string{"a.go": old})

	assert.Equal(t, 1, modified)
	assert.Equal(t, "package a\n"+render(t, "a.go", "proprietary", holder), got["a.go"])
}
