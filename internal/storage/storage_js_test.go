//go:build js && wasm

package storage

import (
	"errors"
	"io/fs"
	"strings"
	"syscall/js"
	"testing"
)

// These tests use an isolated JavaScript storage mock, not a game or browser UI.
func installLocalStorage(t *testing.T, descriptor string) {
	t.Helper()
	global := js.Global()
	object := global.Get("Object")
	previous := object.Call("getOwnPropertyDescriptor", global, "localStorage")
	replacement := global.Get("Function").New("return (" + descriptor + ");").Invoke()
	object.Call("defineProperty", global, "localStorage", replacement)
	t.Cleanup(func() {
		if previous.IsUndefined() {
			global.Delete("localStorage")
		} else {
			object.Call("defineProperty", global, "localStorage", previous)
		}
	})
}

func TestBrowserStorageRoundTrip(t *testing.T) {
	installLocalStorage(t, `{
		configurable: true,
		value: (() => {
			const values = new Map();
			return {
				getItem(key) { return values.has(key) ? values.get(key) : null; },
				setItem(key, value) { values.set(key, String(value)); }
			};
		})()
	}`)
	if _, err := Read("records.json"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing records error = %v, want fs.ErrNotExist", err)
	}
	want := "{\"name\":\"Муртузик\",\"score\":1000}\n"
	if err := Write("records.json", []byte(want)); err != nil {
		t.Fatal(err)
	}
	if err := Write("settings.json", []byte("settings")); err != nil {
		t.Fatal(err)
	}
	if got, err := Read("records.json"); err != nil || string(got) != want {
		t.Fatalf("records = %q, %v, want %q", got, err, want)
	}
	if got, err := Read("settings.json"); err != nil || string(got) != "settings" {
		t.Fatalf("settings = %q, %v", got, err)
	}
	if err := Write("settings.json", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := Read("settings.json"); err != nil || len(got) != 0 {
		t.Fatalf("empty saved value treated as missing: %q, %v", got, err)
	}
}

func TestUnavailableBrowserStorage(t *testing.T) {
	for _, descriptor := range []string{
		`{ configurable: true, get() { throw new Error("access denied"); } }`,
		`{ configurable: true, value: undefined }`,
		`{ configurable: true, value: {
			getItem() { throw new Error("access denied"); },
			setItem() { throw new Error("access denied"); }
		} }`,
	} {
		t.Run(descriptor, func(t *testing.T) {
			installLocalStorage(t, descriptor)
			if _, err := Read("records.json"); err == nil || errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("blocked read error = %v, want an availability error", err)
			}
			if err := Write("records.json", []byte("new")); err == nil {
				t.Fatal("blocked save unexpectedly succeeded")
			}
		})
	}
}

func TestFailedBrowserSavePreservesPreviousData(t *testing.T) {
	installLocalStorage(t, `{
		configurable: true,
		value: {
			getItem() { return "previous records"; },
			setItem() { throw new Error("quota exceeded"); }
		}
	}`)
	if err := Write("records.json", []byte("new records")); err == nil || !strings.Contains(err.Error(), "quota exceeded") {
		t.Fatalf("failed save error = %v", err)
	}
	if got, err := Read("records.json"); err != nil || string(got) != "previous records" {
		t.Fatalf("previous data lost after a failed save: %q, %v", got, err)
	}
}
