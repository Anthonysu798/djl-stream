package configrepository

import (
	"database/sql"
	"errors"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

// productName is what the site is called until the operator has chosen a name.
const productName = "DJL Stream"

// PublicName returns what visitors know the site as. The name that a new server
// comes with is only there for the admin, which asks for another one.
func PublicName(settings interface{ GetServerName() string }) string {
	name := strings.TrimSpace(settings.GetServerName())
	if name == "" || strings.EqualFold(name, config.GetDefaults().Name) {
		return productName
	}
	return name
}

// GetPlatformSettings returns what the operator decided about the platform.
func (r *SqlConfigRepository) GetPlatformSettings() models.PlatformSettings {
	entry, err := r.datastore.Get(platformSettingsKey)
	if errors.Is(err, sql.ErrNoRows) {
		return models.DefaultPlatformSettings()
	}

	// What is false, 0 or empty is not in the entry. Reading it on top of the
	// defaults would bring those back.
	var settings models.PlatformSettings
	if err == nil {
		err = entry.GetObject(&settings)
	}
	if err != nil {
		log.Errorln("unable to read the platform settings, so nobody can sign up:", err)
		settings = models.DefaultPlatformSettings()
		settings.SignupsOpen = false
	}
	return settings
}

// SetPlatformSettings saves what the operator decided about the platform.
func (r *SqlConfigRepository) SetPlatformSettings(settings models.PlatformSettings) error {
	return r.datastore.Save(models.ConfigEntry{Key: platformSettingsKey, Value: settings})
}
