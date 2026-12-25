package authrepository

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// BanIPAddress will persist a new IP address ban to the datastore.
func (r *SqlAuthRepository) BanIPAddress(address, note string) error {
	return r.ban(address, note, false)
}

// BanIPAddressFromOwnChat bans an address from the server's own chat and from
// nothing else. The chats of the channels are not affected.
func (r *SqlAuthRepository) BanIPAddressFromOwnChat(address, note string) error {
	return r.ban(address, note, true)
}

func (r *SqlAuthRepository) ban(address, note string, ownChatOnly bool) error {
	if net.ParseIP(address) == nil {
		return fmt.Errorf("invalid IP address %q", address)
	}
	return r.datastore.GetQueries().BanIPAddress(context.Background(), db.BanIPAddressParams{
		IpAddress:   address,
		Notes:       sql.NullString{String: note, Valid: true},
		OwnChatOnly: ownChatOnly,
	})
}

// IsIPAddressBannedEverywhere leaves out the bans from the server's own chat.
func (r *SqlAuthRepository) IsIPAddressBannedEverywhere(address string) (bool, error) {
	blocked, err := r.datastore.GetQueries().IsIPAddressBlockedEverywhere(context.Background(), address)
	return blocked > 0, err
}

// IsIPAddressBanned returns whether an address is banned from the server's own
// chat, there alone or everywhere.
func (r *SqlAuthRepository) IsIPAddressBanned(address string) (bool, error) {
	blocked, error := r.datastore.GetQueries().IsIPAddressBlocked(context.Background(), address)
	return blocked > 0, error
}

// GetIPAddressBans will return all the banned IP addresses.
func (r *SqlAuthRepository) GetIPAddressBans() ([]generated.IPAddress, error) {
	result, err := r.datastore.GetQueries().GetIPAddressBans(context.Background())
	if err != nil {
		return nil, err
	}

	response := []generated.IPAddress{}
	for _, ip := range result {
		response = append(response, generated.IPAddress{
			IpAddress: &ip.IpAddress,
			Notes:     &ip.Notes.String,
			CreatedAt: &ip.CreatedAt.Time,
		})
	}
	return response, err
}

// RemoveIPAddressBan will remove a previously banned IP address.
func (r *SqlAuthRepository) RemoveIPAddressBan(address string) error {
	return r.datastore.GetQueries().RemoveIPAddressBan(context.Background(), address)
}
