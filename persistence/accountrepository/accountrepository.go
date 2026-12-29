// Package accountrepository stores the people who signed up, their sessions and
// the codes sent to them.
package accountrepository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	idBytes = 12

	// retiredUserName is what messages of a deleted account are signed with.
	retiredUserName = "Deleted user"
	// suspendedUserReason is why the chat user of a suspended account is disabled.
	suspendedUserReason = "The account is suspended."
	// retiredUserReason is why the chat user of a deleted account is.
	retiredUserReason = "The account was deleted."
)

// Reasons for not storing an account.
var (
	ErrUsernameTaken = errors.New("somebody has this username")
	ErrEmailTaken    = errors.New("somebody has this email address")
)

// Repository stores accounts.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// NewAccount is what a new account starts with.
type NewAccount struct {
	Username string
	Email    string
	// EmailKey is Email in the form that has to be unique.
	EmailKey     string
	PasswordHash string
	Language     string
	// HasToConfirm is for an account that is deleted when the address is not
	// confirmed in time, see StartTimeToConfirm.
	HasToConfirm bool
}

// UsernameKey is the form of a username that has to be unique.
func UsernameKey(username string) string {
	return strings.ToLower(username)
}

// Create stores an account together with its chat user, its channel and its
// level. Either all of it exists afterwards or nothing.
func (r *Repository) Create(account NewAccount) (*models.Account, error) {
	id, userID, channelID := newID(), newID(), newID()
	streamKey := models.NewChannelStreamKey()
	chatSettings, err := json.Marshal(models.DefaultChatSettings())
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	err = r.change(func(ctx context.Context, q *db.Queries) error {
		if taken, err := usernameTaken(ctx, q, account.Username); err != nil || taken {
			return firstError(err, ErrUsernameTaken)
		}
		if _, err := q.GetAccountByEmailKey(ctx, account.EmailKey); !errors.Is(err, sql.ErrNoRows) {
			return firstError(err, ErrEmailTaken)
		}
		return firstError(
			q.CreateAccountUser(ctx, db.CreateAccountUserParams{
				ID:              userID,
				DisplayName:     account.Username,
				DisplayColor:    int64(utils.GenerateRandomDisplayColor(config.MaxUserColor)),
				PreviousNames:   sql.NullString{String: account.Username, Valid: true},
				CreatedAt:       sql.NullTime{Time: now, Valid: true},
				AuthenticatedAt: sql.NullTime{Time: now, Valid: true},
			}),
			q.CreateAccount(ctx, db.CreateAccountParams{
				ID:           id,
				UserID:       userID,
				Username:     account.Username,
				UsernameKey:  UsernameKey(account.Username),
				Email:        account.Email,
				EmailKey:     account.EmailKey,
				PasswordHash: account.PasswordHash,
				Language:     account.Language,
				CreatedAt:    now,
				HasToConfirm: account.HasToConfirm,
			}),
			q.CreateAccountChannel(ctx, db.CreateAccountChannelParams{
				ID:            channelID,
				AccountID:     id,
				StreamKey:     streamKey,
				StreamKeyHash: models.HashChannelStreamKey(streamKey),
				ChatSettings:  string(chatSettings),
				CreatedAt:     now,
			}),
			q.CreateAccountLevel(ctx, id),
		)
	})
	if err != nil {
		return nil, err
	}
	return r.ByID(id)
}

// UsernameTaken reports whether somebody has a username, in any case. Names
// that people have proven to be theirs in the server's own chat count too.
func (r *Repository) UsernameTaken(username string) (bool, error) {
	return usernameTaken(context.Background(), r.datastore.GetQueries(), username)
}

func usernameTaken(ctx context.Context, q *db.Queries, username string) (bool, error) {
	key := UsernameKey(username)
	if _, err := q.GetAccountByUsernameKey(ctx, key); !errors.Is(err, sql.ErrNoRows) {
		return err == nil, err
	}
	count, err := q.CountChatUsersNamed(ctx, key)
	return count > 0, err
}

// ByID returns models.ErrAccountNotFound when there is no such account, like
// the other lookups.
func (r *Repository) ByID(id string) (*models.Account, error) {
	return accountFrom(r.datastore.GetQueries().GetAccountByID(context.Background(), id))
}

// ByUserID finds the account of a chat user.
func (r *Repository) ByUserID(userID string) (*models.Account, error) {
	return accountFrom(r.datastore.GetQueries().GetAccountByUserID(context.Background(), userID))
}

// ByUsername does not mind upper and lower case.
func (r *Repository) ByUsername(username string) (*models.Account, error) {
	return accountFrom(r.datastore.GetQueries().GetAccountByUsernameKey(context.Background(), UsernameKey(username)))
}

// ByEmailKey finds the account with an email address.
func (r *Repository) ByEmailKey(emailKey string) (*models.Account, error) {
	return accountFrom(r.datastore.GetQueries().GetAccountByEmailKey(context.Background(), emailKey))
}

// PasswordHash returns the hash of the password of an account.
func (r *Repository) PasswordHash(accountID string) (string, error) {
	row, err := r.datastore.GetQueries().GetAccountByID(context.Background(), accountID)
	if err != nil {
		return "", notFound(err)
	}
	return row.PasswordHash, nil
}

// ChannelID returns the channel of an account.
func (r *Repository) ChannelID(accountID string) (string, error) {
	id, err := r.datastore.GetQueries().GetAccountChannelID(context.Background(), accountID)
	if err != nil {
		return "", notFound(err)
	}
	return id, nil
}

// SetPassword replaces the password, and ends every session and code that came
// before it. emailProven is for somebody who got here with a code that was sent
// to the address of the account.
func (r *Repository) SetPassword(account *models.Account, passwordHash string, emailProven bool) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		if emailProven {
			if err := q.SetAccountEmailVerified(ctx, db.SetAccountEmailVerifiedParams{
				EmailVerifiedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
				ID:              account.ID,
			}); err != nil {
				return err
			}
		}
		return firstError(
			q.SetAccountPassword(ctx, db.SetAccountPasswordParams{PasswordHash: passwordHash, ID: account.ID}),
			q.DeleteAccountCodes(ctx, account.ID),
			endAccess(ctx, q, account),
		)
	})
}

// SetEmail replaces the email address. verified says whether the person has
// proven the new one.
func (r *Repository) SetEmail(accountID, email, emailKey string, verified bool) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		owner, err := q.GetAccountByEmailKey(ctx, emailKey)
		if err == nil && owner.ID != accountID {
			return ErrEmailTaken
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		return firstError(
			q.SetAccountEmail(ctx, db.SetAccountEmailParams{
				Email:           email,
				EmailKey:        emailKey,
				EmailVerifiedAt: sql.NullTime{Time: time.Now().UTC(), Valid: verified},
				ID:              accountID,
			}),
			// They were sent to the address before.
			q.DeleteAccountCodes(ctx, accountID),
		)
	})
}

// SetProfile replaces the public profile.
func (r *Repository) SetProfile(accountID, bio string, links []models.SocialHandle) error {
	encoded, err := json.Marshal(append([]models.SocialHandle{}, links...))
	if err != nil {
		return err
	}
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.SetAccountProfile(ctx, db.SetAccountProfileParams{Bio: bio, Links: string(encoded), ID: accountID})
	})
}

// SetPreferences changes the language and the theme. What is nil stays.
func (r *Repository) SetPreferences(accountID string, language, theme *string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		if language != nil {
			if err := q.SetAccountLanguage(ctx, db.SetAccountLanguageParams{Language: *language, ID: accountID}); err != nil {
				return err
			}
		}
		if theme != nil {
			return q.SetAccountTheme(ctx, db.SetAccountThemeParams{Theme: *theme, ID: accountID})
		}
		return nil
	})
}

// SetAvatar stores the name of the picture, or nothing to have none. It returns
// the one that this replaces, for its file to be deleted. That is read together
// with the change, as another request may have been faster.
func (r *Repository) SetAvatar(accountID, file string) (before string, err error) {
	err = r.change(func(ctx context.Context, q *db.Queries) error {
		account, err := q.GetAccountByID(ctx, accountID)
		before = account.Avatar
		return firstError(notFound(err), q.SetAccountAvatar(ctx, db.SetAccountAvatarParams{Avatar: file, ID: accountID}))
	})
	return before, err
}

// SetBanner is SetAvatar for the banner.
func (r *Repository) SetBanner(accountID, file string) (before string, err error) {
	err = r.change(func(ctx context.Context, q *db.Queries) error {
		account, err := q.GetAccountByID(ctx, accountID)
		before = account.Banner
		return firstError(notFound(err), q.SetAccountBanner(ctx, db.SetAccountBannerParams{Banner: file, ID: accountID}))
	})
	return before, err
}

// ClearProfile takes down everything that somebody wrote or uploaded about
// themselves and their channel, also the titles of past broadcasts. It returns the
// account as it was, for the files of its pictures to be deleted.
func (r *Repository) ClearProfile(accountID string) (before *models.Account, err error) {
	err = r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		if before, err = accountFrom(q.GetAccountByID(ctx, accountID)); err != nil {
			return err
		}
		channelID, err := q.GetAccountChannelID(ctx, accountID)
		return firstError(
			notFound(err),
			q.ClearAccountProfile(ctx, accountID),
			q.ClearChannelTexts(ctx, accountID),
			q.ClearChatRules(ctx, accountID),
			q.ResetAccountUserName(ctx, accountID),
			q.ClearBroadcastTitles(ctx, channelID),
		)
	})
	return before, err
}

// PicturesOfSuspended returns the pictures of suspended accounts, which nobody
// gets to see.
func (r *Repository) PicturesOfSuspended() (avatars, banners []string, err error) {
	rows, err := r.datastore.GetQueries().GetSuspendedPictures(context.Background())
	for _, row := range rows {
		avatars = append(avatars, row.Avatar)
		banners = append(banners, row.Banner)
	}
	return avatars, banners, err
}

// OfUsers returns the accounts of some chat users, by the id of the user. Those
// without one are left out.
func (r *Repository) OfUsers(userIDs []string) (map[string]models.UserAccount, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	rows, err := r.datastore.GetQueries().GetAccountsOfUsers(context.Background(), userIDs)
	found := make(map[string]models.UserAccount, len(rows))
	for _, row := range rows {
		found[row.UserID] = models.UserAccount{ID: row.ID, Username: row.Username}
	}
	return found, err
}

// Suspend keeps somebody out and ends all their access. What is known about them
// goes into a record first, because the sessions and soon the messages are gone.
func (r *Repository) Suspend(account *models.Account, reason string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		current, err := accountFrom(q.GetAccountByID(ctx, account.ID))
		if err != nil {
			return err
		}
		// Another reason for the same suspension has nothing new to record.
		if current.SuspendedAt == nil {
			if _, err := keepRecord(ctx, q, account.ID, models.RecordSafety, models.RecordOfSuspension, reason); err != nil {
				return err
			}
		}
		changed, err := q.SetAccountSuspension(ctx, db.SetAccountSuspensionParams{
			SuspendedAt:     sql.NullTime{Time: time.Now().UTC(), Valid: true},
			SuspendedReason: reason,
			ID:              account.ID,
		})
		if err != nil {
			return err
		}
		if changed == 0 {
			return models.ErrAccountNotFound
		}
		return firstError(
			q.DeleteAccountCodes(ctx, account.ID),
			endAccess(ctx, q, account),
			q.DisableSuspendedUser(ctx, db.DisableSuspendedUserParams{
				DisabledAt:     sql.NullTime{Time: time.Now().UTC(), Valid: true},
				DisabledReason: sql.NullString{String: suspendedUserReason, Valid: true},
				ID:             account.UserID,
			}),
		)
	})
}

// Restore lifts a suspension.
func (r *Repository) Restore(accountID string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		changed, err := q.SetAccountSuspension(ctx, db.SetAccountSuspensionParams{ID: accountID})
		if err != nil {
			return err
		}
		if changed == 0 {
			return models.ErrAccountNotFound
		}
		return q.EnableRestoredUser(ctx, db.EnableRestoredUserParams{
			AccountID:      accountID,
			DisabledReason: sql.NullString{String: suspendedUserReason, Valid: true},
		})
	})
}

// Delete removes an account and everything that hangs on it. Its messages in
// the chats of others stay, without a name. It returns the account as it was at
// the end, for the files of its pictures to be deleted.
//
// Its open reports about others stay as well, without who sent them, or nobody
// would look at what they are about. Reports about messages that others wrote in
// its chat are about them and stay too.
//
// When the account is suspended, or somebody has reported its channel or one of its
// messages or sent a notice about copyright that is still new, a record stays,
// whoever deletes it. Otherwise nothing does.
func (r *Repository) Delete(account *models.Account) (*models.Account, error) {
	return r.deleteIf(account, nil)
}

// deleteIf is Delete, unless mayDelete returns an error within the same change.
func (r *Repository) deleteIf(account *models.Account, mayDelete func(context.Context, *db.Queries) error) (*models.Account, error) {
	var last *models.Account
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		if mayDelete != nil {
			if err := mayDelete(ctx, q); err != nil {
				return err
			}
		}
		var err error
		if last, err = accountFrom(q.GetAccountByID(ctx, account.ID)); err != nil {
			return err
		}
		channelID, err := q.GetAccountChannelID(ctx, account.ID)
		if err != nil {
			return notFound(err)
		}
		openReports, err := q.CountOpenReportsAboutAccount(ctx, account.ID)
		if err != nil {
			return err
		}
		newNotices, err := q.CountCopyrightNoticesWithoutRecord(ctx, account.ID)
		if err != nil {
			return err
		}
		if err := keepLastRecord(ctx, q, last, openReports > 0, newNotices > 0); err != nil {
			return err
		}
		err = firstError(
			q.DeleteChannelReports(ctx, account.ID),
			q.ForgetAccountAsReporter(ctx, account.ID),
			q.DeleteChannelBroadcasts(ctx, channelID),
			q.DeleteAccountBans(ctx, db.DeleteAccountBansParams{ChannelID: channelID, AccountID: account.ID}),
			q.ForgetAccountAsBanner(ctx, account.ID),
			q.DeleteAccountModerators(ctx, db.DeleteAccountModeratorsParams{ChannelID: channelID, AccountID: account.ID}),
			q.DeleteAccountFollows(ctx, db.DeleteAccountFollowsParams{ChannelID: channelID, AccountID: account.ID}),
			q.DeleteMessagesOfChannel(ctx, channelID),
			q.DeleteAccountChannel(ctx, account.ID),
			q.DeleteAccountXPDays(ctx, account.ID),
			q.DeleteAccountLevel(ctx, account.ID),
			q.DeleteAnnouncementRecipient(ctx, account.ID),
			q.DeleteAccountCodes(ctx, account.ID),
			endAccess(ctx, q, account),
			q.RetireAccountUser(ctx, db.RetireAccountUserParams{
				DisplayName:    retiredUserName,
				DisabledAt:     sql.NullTime{Time: time.Now().UTC(), Valid: true},
				DisabledReason: sql.NullString{String: retiredUserReason, Valid: true},
				ID:             account.UserID,
			}),
		)
		if err != nil {
			return err
		}
		_, err = q.DeleteAccount(ctx, account.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return last, nil
}

// keepLastRecord keeps what is known about an account that is about to be deleted,
// if there is a reason to. A notice about copyright needs it for longer.
func keepLastRecord(ctx context.Context, q *db.Queries, account *models.Account, isReported, hasNotice bool) error {
	if account.SuspendedAt == nil && !isReported && !hasNotice {
		return nil
	}
	kind := models.RecordSafety
	if hasNotice {
		kind = models.RecordCopyright
	}
	record, err := keepRecord(ctx, q, account.ID, kind, models.RecordOfDeletion, "")
	if err != nil {
		return err
	}
	return q.SetRecordOfNewCopyrightNotices(ctx, db.SetRecordOfNewCopyrightNoticesParams{RecordID: record.ID, AccountID: account.ID})
}

// endAccess ends every session of an account and voids everything that opens the
// chat as its user.
func endAccess(ctx context.Context, q *db.Queries, account *models.Account) error {
	_, err := q.DeleteOtherAccountSessions(ctx, db.DeleteOtherAccountSessionsParams{AccountID: account.ID})
	return firstError(err, q.DeleteUserAccessTokens(ctx, account.UserID), q.DeleteUserAuth(ctx, account.UserID))
}

// change runs f in a transaction. f must only use the queries it is given, as
// the database has a single connection.
func (r *Repository) change(f func(context.Context, *db.Queries) error) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	ctx := context.Background()
	tx, err := r.datastore.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if err := f(ctx, r.datastore.GetQueries().WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

// firstError returns the first of the errors that is one. Statements that are
// its arguments all run, which is fine in a transaction that is rolled back.
func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrAccountNotFound
	}
	return err
}

func accountFrom(row db.Account, err error) (*models.Account, error) {
	if err != nil {
		return nil, notFound(err)
	}
	return toAccount(row), nil
}

func toAccount(row db.Account) *models.Account {
	links := []models.SocialHandle{}
	if err := json.Unmarshal([]byte(row.Links), &links); err != nil {
		log.Errorf("the links of account %s can't be read: %v", row.ID, err)
		links = []models.SocialHandle{}
	}
	return &models.Account{
		ID:              row.ID,
		UserID:          row.UserID,
		Username:        row.Username,
		Email:           row.Email,
		EmailVerifiedAt: timePointer(row.EmailVerifiedAt),
		ConfirmBy:       secondsPointer(row.ConfirmBy),
		Bio:             row.Bio,
		Links:           links,
		Avatar:          row.Avatar,
		Banner:          row.Banner,
		Language:        row.Language,
		Theme:           row.Theme,
		CreatedAt:       row.CreatedAt,
		SuspendedAt:     timePointer(row.SuspendedAt),
		SuspendedReason: row.SuspendedReason,
	}
}

func secondsPointer(value sql.NullInt64) *time.Duration {
	if !value.Valid {
		return nil
	}
	seconds := time.Duration(value.Int64) * time.Second
	return &seconds
}

func timePointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

// newID returns an identifier that is safe in a path and says nothing about
// when it was made.
func newID() string {
	id := make([]byte, idBytes)
	// It never fails, see crypto/rand.
	_, _ = rand.Read(id)
	return hex.EncodeToString(id)
}
