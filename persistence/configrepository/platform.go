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

// GetPlatformSettings returns what the operator decided about the platform. The
// mail server is the one of the environment while none is saved.
func (r *SqlConfigRepository) GetPlatformSettings() models.PlatformSettings {
	settings := r.savedPlatformSettings()
	if settings.SMTP.Host == "" && r.environment.SMTP.Host != "" {
		settings.SMTP = r.environment.SMTP
	}
	return settings
}

func (r *SqlConfigRepository) savedPlatformSettings() models.PlatformSettings {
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

// SetPlatformSettings saves what the operator decided about the platform. The mail
// server of the environment is not saved with it: its password then stays out of
// the database, and a new one in the environment counts.
func (r *SqlConfigRepository) SetPlatformSettings(settings models.PlatformSettings) error {
	if settings.SMTP == r.environment.SMTP {
		settings.SMTP = models.DefaultPlatformSettings().SMTP
	}
	return r.datastore.Save(models.ConfigEntry{Key: platformSettingsKey, Value: settings})
}

// GetSiteNotice returns what the operator tells everybody, which is empty when
// there is nothing.
func (r *SqlConfigRepository) GetSiteNotice() models.SiteNotice {
	entry, err := r.datastore.Get(siteNoticeKey)
	if errors.Is(err, sql.ErrNoRows) {
		return models.SiteNotice{}
	}
	var notice models.SiteNotice
	if err == nil {
		err = entry.GetObject(&notice)
	}
	if err != nil {
		log.Errorln("unable to read the notice for everybody:", err)
		return models.SiteNotice{}
	}
	return notice
}

// SetSiteNotice saves what the operator tells everybody.
func (r *SqlConfigRepository) SetSiteNotice(notice models.SiteNotice) error {
	return r.datastore.Save(models.ConfigEntry{Key: siteNoticeKey, Value: notice})
}
