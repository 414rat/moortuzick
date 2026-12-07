//go:build js && wasm

package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall/js"
)

const keyPrefix = "Moortuzick/"

// Access the property through Call: even reading localStorage can throw a
// SecurityError, and syscall/js.Get does not translate exceptions into Go panics.
func localStorage() (js.Value, error) {
	value := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	if value.IsUndefined() || value.IsNull() {
		return js.Undefined(), errors.New("хранилище браузера недоступно")
	}
	return value, nil
}

// Read returns the saved contents, or an error matching fs.ErrNotExist.
func Read(name string) (data []byte, err error) {
	defer catchStorageError(&err)
	store, err := localStorage()
	if err != nil {
		return nil, err
	}
	value := store.Call("getItem", keyPrefix+name)
	if value.IsNull() {
		return nil, fs.ErrNotExist
	}
	return []byte(value.String()), nil
}

// Write leaves the existing value intact if the browser rejects the save.
func Write(name string, data []byte) (err error) {
	defer catchStorageError(&err)
	store, err := localStorage()
	if err != nil {
		return err
	}
	store.Call("setItem", keyPrefix+name, string(data))
	return nil
}

func catchStorageError(err *error) {
	if failure := recover(); failure != nil {
		if exception, ok := failure.(js.Error); ok {
			*err = fmt.Errorf("хранилище браузера: %w", exception)
			return
		}
		panic(failure)
	}
}
