package accountrepository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
)

const (
	deviceSecretKey   = "account_device_secret"
	deviceSecretBytes = 32
)

// DeviceSecret returns the secret that signs the cookies of known browsers. It is
// made once and kept, so that they are still known after a restart.
func (r *Repository) DeviceSecret() ([]byte, error) {
	stored, err := r.datastore.GetString(deviceSecretKey)
	if err == nil {
		return hex.DecodeString(stored)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	secret := make([]byte, deviceSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	return secret, r.datastore.SetString(deviceSecretKey, hex.EncodeToString(secret))
}
