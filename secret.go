package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/zalando/go-keyring"
)

// Secret internally uses the os's keyring so its secure ig!
type Secret struct {
	store *KeyStore
}

func NewSecret(store *KeyStore) *Secret {
	return &Secret{
		store,
	}
}

func (f *Secret) getKeyWithUserName(key string) (string, string) {
	userName := os.Getenv("USER")
	return fmt.Sprintf(KEY_FORMAT, userName, key), userName
}

func (f *Secret) DeleteSecure(key string) error {
	keyringKey, userName := f.getKeyWithUserName(key)
	if err := keyring.Delete(keyringKey, userName); err != nil {
		return err
	}

	return f.store.Delete(key)
}

func (f *Secret) WriteSecure(key, data string) error {

	keys := f.store.ReadKeys()
	if slices.Contains(keys, key) {
		return DuplicateKeyError
	}

	keyringKey, userName := f.getKeyWithUserName(key)
	if err := keyring.Set(keyringKey, userName, data); err != nil {
		return err
	}
	return f.store.Write(key)
}

func (f *Secret) ReadSecure(key string) (string, error) {
	keyringKey, userName := f.getKeyWithUserName(key)
	return keyring.Get(keyringKey, userName)
}
