package channelrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// Person is somebody in a list of a channel.
type Person struct {
	Username string
	Avatar   string
	XP       int
	Since    time.Time
	// Until and Reason are for bans.
	Until  *time.Time
	Reason string
}

// Follow makes an account follow a channel and reports whether it did not
// before.
func (r *Repository) Follow(accountID, channelID string, now time.Time) (bool, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	added, err := r.datastore.GetQueries().AddChannelFollow(context.Background(), db.AddChannelFollowParams{
		CreatedAt: now.UTC(),
		AccountID: accountID,
		ChannelID: channelID,
	})
	return added > 0, err
}

// Unfollow reports whether the account followed the channel.
func (r *Repository) Unfollow(accountID, channelID string) (bool, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	removed, err := r.datastore.GetQueries().RemoveChannelFollow(context.Background(), db.RemoveChannelFollowParams{
		AccountID: accountID,
		ChannelID: channelID,
	})
	return removed > 0, err
}

// Followed returns the channels an account follows, the ones that were live
// last first, and how many there are.
func (r *Repository) Followed(accountID string, limit int) ([]models.Channel, int, error) {
	total, err := r.datastore.GetQueries().CountFollowedChannels(context.Background(), accountID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.datastore.GetQueries().GetFollowedChannels(context.Background(), db.GetFollowedChannelsParams{
		AccountID: accountID,
		Limit:     int64(limit),
	})
	channels := make([]models.Channel, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, toChannel(row.ChannelDetail))
	}
	return channels, int(total), err
}

// FollowerCount returns how many followers a channel has.
func (r *Repository) FollowerCount(channelID string) (int, error) {
	count, err := r.datastore.GetQueries().CountChannelFollowers(context.Background(), channelID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, models.ErrChannelNotFound
	}
	return int(count), err
}

// Followers returns some followers of a channel, the newest first.
func (r *Repository) Followers(channelID string, offset, limit int) ([]Person, error) {
	rows, err := r.datastore.GetQueries().GetChannelFollowers(context.Background(), db.GetChannelFollowersParams{
		ChannelID: channelID,
		Limit:     int64(limit),
		Offset:    int64(offset),
	})
	people := make([]Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, Person{Username: row.Username, Avatar: row.Avatar, XP: int(row.Xp), Since: row.CreatedAt})
	}
	return people, err
}

// NewFollowers returns how many people followed a channel on each UTC day since
// start, for the days on which anybody did. Those who left again don't count.
func (r *Repository) NewFollowers(channelID string, start time.Time) (map[string]int, error) {
	rows, err := r.datastore.GetQueries().CountNewChannelFollowersPerDay(context.Background(), db.CountNewChannelFollowersPerDayParams{
		ChannelID: channelID,
		CreatedAt: start.UTC(),
	})
	days := make(map[string]int, len(rows))
	for _, row := range rows {
		days[row.Day] = int(row.Followers)
	}
	return days, err
}
