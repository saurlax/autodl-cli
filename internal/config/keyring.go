package config

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const KeyringService = "autodl-cli"
const KeyringUser = "developer-token"

// SecretStore allows credential behavior to be tested without a desktop session.
type SecretStore interface {
	Get() (string, error)
	Set(string) error
}

type SystemStore struct{}

// WebStore deliberately uses a different account from the developer token.
type WebStore struct{}

func (WebStore) Get() (string, error) {
	token, err := keyring.Get(KeyringService, "web-token")
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	return token, err
}

func (WebStore) Set(token string) error {
	return keyring.Set(KeyringService, "web-token", token)
}

func (SystemStore) Get() (string, error) {
	token, err := keyring.Get(KeyringService, KeyringUser)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	return token, err
}

func (SystemStore) Set(token string) error {
	return keyring.Set(KeyringService, KeyringUser, token)
}
