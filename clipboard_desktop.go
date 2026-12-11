// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build !js

package wesktop

// isClipboardAvailable always returns true on desktop platforms
// where clipboard access is always available.
func IsClipboardAvailable() bool {
	return true
}
