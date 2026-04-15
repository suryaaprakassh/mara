package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path"
	"slices"
)

var DuplicateKeyError = errors.New("Key Already Exists!")

type KeyStorePayload struct {
	Keys []string `json:"keys"`
}

type KeyStore struct {
	path    string
	payload *KeyStorePayload
}

func NewKeyStore() *KeyStore {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err.Error())
	}

	filePath := path.Join(home, CONFIG_FILE_NAME)

	store := &KeyStore{
		path: filePath,
		payload: &KeyStorePayload{
			Keys: make([]string, 0),
		},
	}
	file, err := os.OpenFile(store.path, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		log.Fatalf("Error opening config: %v", err.Error())
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(store.payload); err != nil {
		if !errors.Is(err, io.EOF) {
			log.Fatalf("Error decoding config: %v", err.Error())
		}
	}
	return store
}

func (s *KeyStore) ReadKeys() []string {
	return s.payload.Keys
}

func (s *KeyStore) do(fn func(s *KeyStore) error) error {
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := fn(s); err != nil {
		return err
	}

	if err := json.NewEncoder(file).Encode(s.payload); err != nil {
		return err
	}

	return nil
}

// NOTE: Assumes that the keys will be unique
func (s *KeyStore) Write(key string) error {
	fn := func(s *KeyStore) error {
		s.payload.Keys = append(s.payload.Keys, key)
		return nil
	}
	return s.do(fn)
}

func (s *KeyStore) Delete(key string) error {
	fn := func(s *KeyStore) error {
		s.payload.Keys = slices.DeleteFunc(s.payload.Keys, func(k string) bool {
			return k == key
		})
		return nil
	}
	return s.do(fn)
}
