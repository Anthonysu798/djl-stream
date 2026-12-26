package authrepository

import (
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

type AuthRepository interface {
	BanIPAddress(address, note string) error
	BanIPAddressFromOwnChat(address, note string) error
	IsIPAddressBanned(address string) (bool, error)
	IsIPAddressBannedEverywhere(address string) (bool, error)
	GetIPAddressBans() ([]generated.IPAddress, error)
	RemoveIPAddressBan(address string) error
}
