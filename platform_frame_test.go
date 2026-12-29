// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build !js && !wasm

package wesktop

import (
	"errors"
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Platform-frame pin suite (2026-12-29 session, backlog Platform frame arc):
// the desktop half of the clipboard/picker/save frame gets guard-panic and
// contract pins. The wasm halves (promise plumbing, FileReader error path,
// exactly-once callback, blob download) are not unit-observable off-js —
// example_platform is the WASM verify harness, per the AGENTS threading-test
// rule.

var errFrameUnset = errors.New("callback-not-invoked")

func TestClipboardSentinelsAreDistinctAndWrappable(t *testing.T) {
	pair := []error{ErrClipboardUnavailable, ErrClipboardAccessDenied, ErrClipboardEmpty}
	for i, a := range pair {
		if a == nil {
			t.Fatalf("sentinel %d is nil", i)
		}
		for j, b := range pair {
			if i != j && errors.Is(a, b) {
				t.Fatalf("sentinels %d and %d collide", i, j)
			}
		}
		wrapped := fmt.Errorf("context: %w: detail", a)
		if !errors.Is(wrapped, a) {
			t.Fatalf("wrapped %v does not match %v", wrapped, a)
		}
	}
}

func TestCopyTextRequiresCallback(t *testing.T) {
	expectGuardPanics(t, "requires a non-nil", func() { CopyText("x", nil) })
}

func TestPasteTextRequiresCallback(t *testing.T) {
	expectGuardPanics(t, "requires a non-nil", func() { PasteText(nil) })
}

func TestShowNativeFilePickerRequiresCallback(t *testing.T) {
	expectGuardPanics(t, "requires a non-nil", func() { ShowNativeFilePicker(nil, nil) })
	expectGuardPanics(t, "requires a non-nil", func() { ShowNativeFilePickerWithDone(nil, nil, nil) })
}

func TestSaveImageToFileWithDoneRequiresCallback(t *testing.T) {
	expectGuardPanics(t, "requires a non-nil", func() {
		SaveImageToFileWithDone(nil, fyne.Size{}, nil, nil, nil)
	})
	expectGuardPanics(t, "requires a non-nil", func() {
		SaveImageToFileAsWithDone(nil, fyne.Size{}, "x.png", nil, nil)
	})
}

func TestCopyPasteTextRoundTripDesktop(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)

	copyErr := errFrameUnset
	CopyText("frame round trip", func(err error) { copyErr = err })
	if copyErr == errFrameUnset {
		t.Fatal("CopyText callback not invoked synchronously")
	}
	if copyErr != nil {
		t.Fatalf("CopyText reported error: %v", copyErr)
	}

	const notCalled = "callback-not-invoked"
	text := notCalled
	pasteErr := errFrameUnset
	PasteText(func(s string, err error) { text, pasteErr = s, err })
	if pasteErr == errFrameUnset || text == notCalled {
		t.Fatal("PasteText callback not invoked synchronously")
	}
	if pasteErr != nil {
		t.Fatalf("PasteText reported error: %v", pasteErr)
	}
	if text != "frame round trip" {
		t.Fatalf("round trip mismatch: %q", text)
	}
}
