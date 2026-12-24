package configrepository

import (
	"database/sql"
	"errors"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

// GetPrivateStream returns who may watch. It is an error when the setting is
// there but cannot be read, so that nobody mistakes that for a public stream.
func (r *SqlConfigRepository) GetPrivateStream() (models.PrivateStream, error) {
	entry, err := r.datastore.Get(privateStreamKey)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PrivateStream{}, nil
	}
	if err != nil {
		return models.PrivateStream{}, err
	}

	var settings models.PrivateStream
	if err := entry.GetObject(&settings); err != nil {
		return models.PrivateStream{}, err
	}
	return settings, nil
}

// SetPrivateStream saves who may watch.
func (r *SqlConfigRepository) SetPrivateStream(settings models.PrivateStream) error {
	return r.datastore.Save(models.ConfigEntry{Key: privateStreamKey, Value: settings})
}

// IsStreamPrivate returns whether watching takes a password. It is true as well
// when that cannot be found out.
func (r *SqlConfigRepository) IsStreamPrivate() bool {
	settings, err := r.GetPrivateStream()
	if err != nil {
		log.Errorln("unable to read whether the stream is private, so it is taken to be:", err)
		return true
	}
	return settings.Enabled
}
