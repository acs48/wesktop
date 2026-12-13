// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Regression harness for backlog item P0-3 (utility_formgen.go): the
// onchange reflect.Call sites must validate the callback signature instead of
// panicking inside entry event handlers, and createFormItems must tolerate
// nil / non-struct / nil-pointer entries.

type fgGood struct {
	Name string `formgen:"desc=[Name];onchange=[OnChange]"`
}

func (h *fgGood) OnChange(s string, err error) {
	fgCalled = true
	fgGotStr = s
	fgGotErr = err != nil
}

type fgArity struct {
	Name string `formgen:"desc=[Name];onchange=[OnChange]"`
}

func (h *fgArity) OnChange(s string) {}

type fgErrType struct {
	Name string `formgen:"desc=[Name];onchange=[OnChange]"`
}

func (h *fgErrType) OnChange(s string, s2 string) {}

type fgValType struct {
	Age int `formgen:"desc=[Age];onchange=[OnChange]"`
}

func (h *fgValType) OnChange(s string, err error) {}

type fgPlain struct {
	Name string `formgen:"desc=[Name]"`
}

var (
	fgCalled bool
	fgGotStr string
	fgGotErr bool
)

func fgEntry(t *testing.T, fgu *FormGenUtility) *widget.Entry {
	t.Helper()
	if len(fgu.formItems) == 0 {
		t.Fatal("form has no items")
	}
	e, ok := fgu.formItems[0].Widget.(*widget.Entry)
	if !ok {
		t.Fatalf("first form item is %T, want *widget.Entry", fgu.formItems[0].Widget)
	}
	return e
}

func TestP03FormGenOnChangeValid(t *testing.T) {
	fgCalled, fgGotStr, fgGotErr = false, "", false
	w := p03Window(t)

	fgu := NewFormGenDialog([]interface{}{&fgGood{Name: "x"}}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgEntry(t, fgu).OnChanged("hello")

	if !fgCalled {
		t.Error("valid onchange callback was not invoked")
	}
	if fgGotStr != "hello" || fgGotErr {
		t.Errorf("onchange received (%q, err=%v), want (\"hello\", err=nil)", fgGotStr, fgGotErr)
	}
}

func TestP03FormGenOnChangeBadSignatures(t *testing.T) {
	cases := []struct {
		name  string
		entry interface{}
		value string
	}{
		{"wrong arity", &fgArity{}, "hello"},
		{"second param not error", &fgErrType{}, "hello"},
		{"first param not field type", &fgValType{}, "7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fgCalled, fgGotStr, fgGotErr = false, "", false
			w := p03Window(t)

			fgu := NewFormGenDialog([]interface{}{tc.entry}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
			// Must not panic and must not invoke the unusable callback. A
			// signature rejected at construction leaves no OnChanged wired
			// up at all; one only caught at call time must skip silently.
			e := fgEntry(t, fgu)
			if e.OnChanged != nil {
				e.OnChanged(tc.value)
			}
			if fgCalled {
				t.Error("bad-signature callback must be disabled, but it ran")
			}
		})
	}
}

func TestP03FormGenNilAndNonStructEntries(t *testing.T) {
	w := p03Window(t)

	fgu := NewFormGenDialog([]interface{}{nil, 42, (*fgPlain)(nil), &fgPlain{Name: "ok"}},
		"t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	if len(fgu.formItems) != 1 {
		t.Fatalf("form built %d items from [nil, int, nil-ptr, struct], want 1", len(fgu.formItems))
	}
	e, ok := fgu.formItems[0].Widget.(*widget.Entry)
	if !ok {
		t.Fatalf("item widget is %T, want *widget.Entry", fgu.formItems[0].Widget)
	}
	if e == nil {
		t.Fatal("nil entry for the valid struct entry")
	}
}

// Sanity on the harness itself: fgValType's field really is an int so the
// In(0)-mismatch case is meaningful.
func TestP03FormGenHarnessTypes(t *testing.T) {
	v := reflect.ValueOf(fgValType{}).Field(0)
	if v.Kind() != reflect.Int {
		t.Fatalf("harness drift: fgValType.Age kind = %v, want int", v.Kind())
	}
}
