package fediverse

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	accessToken     = "fake-access-token"
	account         = "blah@example.com"
	address         = "198.51.100.7"
	userID          = "fake-user-id"
	userDisplayName = "fake-user-display-name"
)

func TestOTPFlowValidation(t *testing.T) {
	svc := New()
	r, success, err := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)
	if err != nil {
		t.Error(err)
	}

	if !success {
		t.Error("Registration should be permitted.")
	}

	if r.Code == "" {
		t.Error("Code is empty")
	}

	if r.Account != account {
		t.Error("Account is not set correctly")
	}

	if r.Timestamp.IsZero() {
		t.Error("Timestamp is empty")
	}

	valid, registration := svc.ValidateFediverseOTP(accessToken, r.Code)
	if !valid {
		t.Error("Code is not valid")
	}

	if registration.Account != account {
		t.Error("Account is not set correctly")
	}

	if registration.UserID != userID {
		t.Error("UserID is not set correctly")
	}

	if registration.UserDisplayName != userDisplayName {
		t.Error("UserDisplayName is not set correctly")
	}
}

func TestOTPFlowLimitsFailedAttempts(t *testing.T) {
	svc := New()
	token := "attempt-limit-token"
	registration, _, err := svc.RegisterFediverseOTP(token, userID, userDisplayName, account, address)
	if err != nil {
		t.Fatal(err)
	}

	for attempt := 1; attempt < maxOTPAttempts; attempt++ {
		if valid, _ := svc.ValidateFediverseOTP(token, "wrong-code"); valid {
			t.Fatalf("wrong code succeeded on attempt %d", attempt)
		}
		pending, ok := svc.pendingAuthRequests[token]
		if !ok {
			t.Fatalf("request was removed before attempt limit on attempt %d", attempt)
		}
		if pending.FailedAttempts != attempt {
			t.Fatalf("failed attempts = %d, want %d", pending.FailedAttempts, attempt)
		}
	}

	if valid, _ := svc.ValidateFediverseOTP(token, registration.Code); !valid {
		t.Fatal("correct code should succeed before the attempt limit")
	}

	exhaustedToken := "exhausted-attempt-token"
	exhausted, _, err := svc.RegisterFediverseOTP(exhaustedToken, userID, userDisplayName, account, address)
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= maxOTPAttempts; attempt++ {
		if valid, _ := svc.ValidateFediverseOTP(exhaustedToken, "wrong-code"); valid {
			t.Fatalf("wrong code succeeded on attempt %d", attempt)
		}
	}
	if _, ok := svc.pendingAuthRequests[exhaustedToken]; ok {
		t.Fatal("request remained after the attempt limit")
	}
	if valid, _ := svc.ValidateFediverseOTP(exhaustedToken, exhausted.Code); valid {
		t.Fatal("correct code succeeded after the attempt limit")
	}
}

func TestSingleOTPFlowRequest(t *testing.T) {
	svc := New()
	r1, _, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)
	r2, s2, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)

	if r1.Code != r2.Code {
		t.Error("Only one registration should be permitted.")
	}

	if s2 {
		t.Error("Second registration should not be permitted.")
	}
}

func TestReplacePendingWhenAccountDiffers(t *testing.T) {
	svc := New()
	token := "retry-token"

	first, _, _ := svc.RegisterFediverseOTP(token, userID, userDisplayName, "wrong@example.com", address)

	// A different account replaces the pending request with a fresh code.
	second, ok, _ := svc.RegisterFediverseOTP(token, userID, userDisplayName, "right@example.com", address)
	if !ok {
		t.Fatal("a request for a different account should replace the pending one")
	}
	if second.Code == first.Code {
		t.Error("replacement should issue a new code")
	}

	// The same account is still blocked from re-sending.
	if _, ok, _ := svc.RegisterFediverseOTP(token, userID, userDisplayName, "right@example.com", address); ok {
		t.Error("a duplicate request for the same account should be blocked")
	}

	// Only the replacement code is valid now.
	if valid, _ := svc.ValidateFediverseOTP(token, first.Code); valid {
		t.Error("the replaced code should no longer validate")
	}
	if valid, _ := svc.ValidateFediverseOTP(token, second.Code); !valid {
		t.Error("the replacement code should validate")
	}
}

func TestAccountCaseInsensitive(t *testing.T) {
	svc := New()
	account := "Account@example.com"
	accessToken := "another-fake-access-token"
	r1, _, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)
	_, reg1 := svc.ValidateFediverseOTP(accessToken, r1.Code)

	// Simulate second auth with account in different case
	r2, _, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, strings.ToUpper(account), address)
	_, reg2 := svc.ValidateFediverseOTP(accessToken, r2.Code)

	if reg1.Account != reg2.Account {
		t.Errorf("Account names should be case-insensitive: %s %s", reg1.Account, reg2.Account)
	}
}

func TestLimitGlobalPendingRequests(t *testing.T) {
	svc := New()
	for i := 0; i < maxPendingRequests; i++ {
		at, _ := utils.GenerateRandomString(10)
		uid, _ := utils.GenerateRandomString(10)
		account := at + "@example.com"

		_, success, error := svc.RegisterFediverseOTP(at, uid, "userDisplayName", account, "")
		if !success {
			t.Error("Registration should be permitted.", i, " of ", len(svc.pendingAuthRequests))
		}
		if error != nil {
			t.Error(error)
		}
	}

	// This one should fail
	at, _ := utils.GenerateRandomString(10)
	uid, _ := utils.GenerateRandomString(10)
	account := at + "@example.com"
	_, success, error := svc.RegisterFediverseOTP(at, uid, "userDisplayName", account, "")
	if success {
		t.Error("Registration should not be permitted.")
	}
	if error == nil {
		t.Error("Error should be returned.")
	}
}

// newServiceAt returns a service whose clock is moved by the returned function.
func newServiceAt() (*Service, func(time.Duration)) {
	now := time.Now()
	svc := New()
	svc.now = func() time.Time { return now }
	return svc, func(d time.Duration) { now = now.Add(d) }
}

func TestGuessesAreCountedForTheAccount(t *testing.T) {
	svc, _ := newServiceAt()
	sent, guesses := 0, 0
	for round := range 1000 {
		token := fmt.Sprint("stranger-", round)
		_, send, err := svc.RegisterFediverseOTP(token, userID, userDisplayName, account, fmt.Sprint("address-", round))
		if err != nil {
			break
		}
		if send {
			sent++
		}
		for range maxOTPAttempts {
			svc.ValidateFediverseOTP(token, "WRONG234")
			guesses++
		}
	}
	if guesses != maxAccountFailures {
		t.Errorf("%d guesses were possible, want %d", guesses, maxAccountFailures)
	}
	if sent != 1 {
		t.Errorf("the account was sent %d messages, want 1", sent)
	}
}

func TestStrangerCannotLockTheOwnerOut(t *testing.T) {
	svc, wait := newServiceAt()

	// The stranger asks for a code and uses up every guess they have.
	sent, _, err := svc.RegisterFediverseOTP("stranger", "stranger-id", "stranger", account, "stranger-address")
	if err != nil {
		t.Fatal(err)
	}
	for range maxOTPAttempts {
		svc.ValidateFediverseOTP("stranger", "WRONG234")
	}

	// The owner has that code in their inbox, and it signs in the owner.
	_, again, err := svc.RegisterFediverseOTP("owner", "owner-id", "owner", "@"+account, address)
	if err != nil || again {
		t.Fatalf("owner's request: sent again = %v, error = %v", again, err)
	}
	valid, registration := svc.ValidateFediverseOTP("owner", sent.Code)
	if !valid || registration.UserID != "owner-id" {
		t.Fatalf("the owner could not sign in with the code in their inbox: %v %+v", valid, registration)
	}

	// Even an account that was closed to guesses opens with its next code.
	for i := range maxAccountFailures/maxOTPAttempts + 1 {
		token := fmt.Sprint("stranger-", i)
		_, _, _ = svc.RegisterFediverseOTP(token, "stranger-id", "stranger", account, fmt.Sprint("address-", i))
		for range maxOTPAttempts {
			svc.ValidateFediverseOTP(token, "WRONG234")
		}
	}
	if _, _, err := svc.RegisterFediverseOTP("owner", "owner-id", "owner", account, address); err == nil {
		t.Fatal("the account should be closed for now")
	}
	wait(registrationTimeout)
	next, send, err := svc.RegisterFediverseOTP("owner", "owner-id", "owner", account, address)
	if err != nil || !send {
		t.Fatalf("no new code after the last one ended: sent = %v, error = %v", send, err)
	}
	if valid, _ := svc.ValidateFediverseOTP("owner", next.Code); !valid {
		t.Fatal("the new code does not work")
	}
}

func TestMessagesToOneAccountSlowDown(t *testing.T) {
	svc, wait := newServiceAt()
	const step = time.Minute

	sent := 0
	for i := range int(24 * time.Hour / step) {
		_, send, err := svc.RegisterFediverseOTP(fmt.Sprint("stranger-", i), userID, userDisplayName, account, fmt.Sprint("address-", i))
		if err != nil {
			t.Fatal(err)
		}
		if send {
			sent++
		}
		if i%60 == 0 {
			svc.prune()
		}
		wait(step)
	}
	if sent > 27 {
		t.Errorf("one account was sent %d messages in a day, want 27 at most", sent)
	}
}

func TestOneAddressIsLimited(t *testing.T) {
	svc, _ := newServiceAt()
	for i := range requestsPerAddress {
		if _, _, err := svc.RegisterFediverseOTP(fmt.Sprint(i), userID, userDisplayName, fmt.Sprintf("a%d@example.com", i), address); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.RegisterFediverseOTP("more", userID, userDisplayName, "more@example.com", address); !errors.Is(err, errAddressLimit) {
		t.Errorf("error = %v, want %v", err, errAddressLimit)
	}
	if _, _, err := svc.RegisterFediverseOTP("other", userID, userDisplayName, "more@example.com", "other-address"); err != nil {
		t.Errorf("another address was turned away: %v", err)
	}
}

func TestOneAccountHasOneLimitHoweverItIsWritten(t *testing.T) {
	svc, _ := newServiceAt()
	sent := 0
	for i, spelling := range []string{
		"owner@example.com", "@owner@example.com", " Owner@Example.com ", "owner@example.com:443", "owner@example.com.",
		"owner@example.com/", "owner@example.com?x", "owner@example.com#x", "owner@example.com:0443", "owner@ex%61mple.com", "owner", "@owner@", "@@owner@example.com",
	} {
		if _, send, _ := svc.RegisterFediverseOTP(fmt.Sprint(i), userID, userDisplayName, spelling, ""); send {
			sent++
		}
	}
	if sent != 1 {
		t.Errorf("the account was sent %d messages, want 1", sent)
	}
}

func TestCodeThatWasNotSentIsForgotten(t *testing.T) {
	svc, _ := newServiceAt()
	registration, _, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)
	svc.CancelFediverseOTP(registration)
	if _, send, err := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address); !send || err != nil {
		t.Errorf("sent = %v, error = %v, want another try", send, err)
	}
}

func TestCodeIsEasyToType(t *testing.T) {
	svc, _ := newServiceAt()
	registration, _, _ := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, account, address)
	if len(registration.Code) != codeLength || strings.ContainsAny(registration.Code, "01IO") {
		t.Fatalf("code = %q", registration.Code)
	}
	typed := " " + strings.ToLower(FormatCode(registration.Code)) + " "
	if valid, _ := svc.ValidateFediverseOTP(accessToken, typed); !valid {
		t.Errorf("%q was not accepted for %q", typed, registration.Code)
	}
}

func TestMemoryIsBounded(t *testing.T) {
	svc, wait := newServiceAt()
	for i := range maxAccounts + 100 {
		_, _, _ = svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, fmt.Sprintf("a%d@example.com", i), "")
	}
	if len(svc.accounts) != maxAccounts {
		t.Errorf("remembers %d accounts, want %d", len(svc.accounts), maxAccounts)
	}
	wait(registrationTimeout + slowCodeTimeout)
	if _, _, err := svc.RegisterFediverseOTP(accessToken, userID, userDisplayName, "new@example.com", ""); err != nil {
		t.Errorf("old accounts were not forgotten: %v", err)
	}
}
