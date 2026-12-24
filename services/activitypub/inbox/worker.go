package inbox

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"code.superseriousbusiness.org/activity/streams"
	"code.superseriousbusiness.org/activity/streams/vocab"
	"github.com/go-fed/httpsig"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/activitypub/apmodels"
)

func (s *Service) handle(request apmodels.InboxRequest) {
	keyOwner, err := s.Verify(request.Request, request.Body)
	if err != nil {
		log.Debugln("Error in attempting to verify request", err)
		return
	}
	if keyOwner == nil {
		log.Debugln("Request failed verification")
		return
	}

	if !s.handleVerifiedIngress(request.Request.Context(), request.Body, keyOwner) {
		return
	}

	if err := s.resolver.Resolve(context.Background(), request.Body, s.handleUpdateRequest, s.handleFollowInboxRequest, s.handleLikeRequest, s.handleAnnounceRequest, s.handleUndoInboxRequest, s.handleCreateRequest, s.handleOfferInboxRequest, s.handleAcceptInboxRequest, s.handleRejectInboxRequest, s.handleLeaveInboxRequest, s.handleQuoteRequestInboxRequest); err != nil {
		log.Debugln("resolver error:", err)
	}
}

func (s *Service) handleVerifiedIngress(ctx context.Context, body []byte, keyOwner *url.URL) bool {
	actorIRI, err := actorIRIFromActivity(body)
	if err != nil {
		log.Warnln("rejecting inbound activity: unable to bind actor to signing key:", err)
		return false
	}
	if keyOwner == nil {
		log.Warnf("rejecting inbound activity: actor %q has no signing key owner", actorIRI)
		return false
	}
	resolvedIRI, err := resolvedActorIRI(ctx, body)
	if err != nil {
		log.Warnln("rejecting inbound activity: unable to resolve its actor:", err)
		return false
	}
	if !isKeyOwner(actorIRI, keyOwner) || (resolvedIRI != "" && !isKeyOwner(resolvedIRI, keyOwner)) {
		log.Warnf("rejecting inbound activity: actor %q does not match signing key owner %q", actorIRI, keyOwner.String())
		return false
	}

	payload := append(json.RawMessage(nil), body...)
	s.publishFediverseEvent(ctx, models.FediverseActivity, payload)
	return true
}

// actorIRIFromActivity extracts the top-level "actor" IRI from a raw inbound
// ActivityPub activity. The actor may be a string IRI, an object with an "id",
// or an array of one of either. The names are matched exactly, as the resolver
// does, and not in any case, as decoding into a struct would.
func actorIRIFromActivity(body []byte) (string, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return "", errors.Wrap(err, "unable to parse activity body")
	}
	return iriFromRawActor(envelope["actor"])
}

func iriFromRawActor(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", errors.New("activity has no actor")
	}

	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		if asString == "" {
			return "", errors.New("actor IRI is empty")
		}
		return asString, nil
	}

	var asObject map[string]json.RawMessage
	if err := json.Unmarshal(raw, &asObject); err == nil {
		var id string
		if err := json.Unmarshal(asObject["id"], &id); err == nil && id != "" {
			return id, nil
		}
	}

	var asArray []json.RawMessage
	if err := json.Unmarshal(raw, &asArray); err == nil && len(asArray) == 1 {
		return iriFromRawActor(asArray[0])
	}

	return "", errors.New("unable to determine actor IRI from activity")
}

// resolvedActorIRI returns the actor that the handlers will see. It can differ
// from the one in the raw activity, whose context may give "actor" another
// name. It is empty for a type of activity that no handler knows.
func resolvedActorIRI(ctx context.Context, body []byte) (string, error) {
	var activity map[string]interface{}
	if err := json.Unmarshal(body, &activity); err != nil {
		return "", err
	}
	resolved, err := streams.ToType(ctx, activity)
	if err != nil {
		// The handlers can't resolve it either.
		return "", nil
	}
	withActor, ok := resolved.(interface {
		GetActivityStreamsActor() vocab.ActivityStreamsActorProperty
	})
	if !ok {
		return "", nil
	}
	return activityActorIRI(withActor.GetActivityStreamsActor())
}

// isKeyOwner reports whether the activity actor IRI is the verified key owner.
// The host alone is not enough: any user of a server could then act as every
// other user of it.
func isKeyOwner(actorIRI string, keyOwner *url.URL) bool {
	actor, err := url.Parse(actorIRI)
	if err != nil || actor.Hostname() == "" {
		return false
	}
	return strings.EqualFold(actor.Scheme, keyOwner.Scheme) &&
		strings.EqualFold(actor.Host, keyOwner.Host) &&
		actor.EscapedPath() == keyOwner.EscapedPath() &&
		actor.RawQuery == keyOwner.RawQuery &&
		(actor.Fragment == "" || actor.Fragment == keyOwner.Fragment)
}

// maxRequestDateAge / maxRequestDateSkew bound how far an inbound request's
// signed Date may be from now. The window is generous to tolerate clock skew
// and delivery/queue delay while still limiting how long a captured,
// validly-signed request can be replayed.
const (
	maxRequestDateAge  = 1 * time.Hour
	maxRequestDateSkew = 1 * time.Hour
)

// requestDateWithinTolerance checks that a present, parseable Date header is
// recent. It is intentionally lenient: a missing or unparseable Date is not an
// error (to avoid rejecting otherwise-valid federation from senders that omit
// or format it unusually). Senders that sign a standard Date — DJL Stream,
// Mastodon, etc. — get replay bounding because the signed Date can't be altered
// without invalidating the signature.
func requestDateWithinTolerance(request *http.Request) error {
	dateHeader := request.Header.Get("Date")
	if dateHeader == "" {
		return nil
	}

	sent, err := http.ParseTime(dateHeader)
	if err != nil {
		log.Debugln("inbound request has an unparseable Date header, skipping freshness check:", dateHeader)
		return nil
	}

	now := time.Now()
	if now.Sub(sent) > maxRequestDateAge {
		return fmt.Errorf("request Date is too old (possible replay): %s", dateHeader)
	}
	if sent.Sub(now) > maxRequestDateSkew {
		return fmt.Errorf("request Date is too far in the future: %s", dateHeader)
	}

	return nil
}

func signedHeaders(signature string) (map[string]struct{}, error) {
	headers := make(map[string]struct{})
	for _, component := range strings.Split(signature, ",") {
		kv := strings.SplitN(strings.TrimSpace(component), "=", 2)
		if len(kv) != 2 {
			return nil, errors.New("malformed HTTP signature parameter")
		}
		if strings.EqualFold(kv[0], "headers") {
			for _, header := range strings.Fields(strings.Trim(kv[1], "\"")) {
				headers[strings.ToLower(header)] = struct{}{}
			}
			return headers, nil
		}
	}
	return headers, nil
}

func verifyRequestBody(request *http.Request, body []byte) error {
	digest := request.Header.Get("Digest")
	if digest == "" {
		return errors.New("request body digest is missing or malformed")
	}

	for _, candidate := range strings.Split(digest, ",") {
		parts := strings.SplitN(strings.TrimSpace(candidate), "=", 2)
		if len(parts) != 2 {
			continue
		}

		var actual []byte
		switch strings.ToUpper(strings.TrimSpace(parts[0])) {
		case "SHA-256":
			sum := sha256.Sum256(body)
			actual = sum[:]
		case "SHA-512":
			sum := sha512.Sum512(body)
			actual = sum[:]
		default:
			continue
		}

		expected, err := base64.StdEncoding.DecodeString(strings.TrimSpace(parts[1]))
		if err == nil && subtle.ConstantTimeCompare(actual, expected) == 1 {
			return nil
		}
	}

	return errors.New("request body digest does not match")
}

// Verify validates the HTTP signature of an inbound request against the
// signing actor's public key and checks it against blocked domains/actors. On
// success it returns the verified key owner's actor IRI (used by the caller to
// bind the activity's actor to its signer); on failure it returns a nil IRI
// and an error.
// nolint: cyclop
func (s *Service) Verify(request *http.Request, body []byte) (*url.URL, error) {
	verifier, err := httpsig.NewVerifier(request)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create key verifier for request")
	}
	pubKeyID, err := url.Parse(verifier.KeyId())
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse key to get key ID")
	}

	// Force federation only via servers using https.
	if pubKeyID.Scheme != "https" {
		return nil, errors.New("federated servers must use https: " + pubKeyID.String())
	}

	signature := request.Header.Get("signature")
	if signature == "" {
		return nil, errors.New("http signature header not found in request")
	}
	signed, err := signedHeaders(signature)
	if err != nil {
		return nil, err
	}
	for _, required := range []string{httpsig.RequestTarget, "host", "date", "digest"} {
		if _, ok := signed[strings.ToLower(required)]; !ok {
			return nil, errors.Errorf("http signature does not sign required header %q", required)
		}
	}
	if err := verifyRequestBody(request, body); err != nil {
		return nil, err
	}

	var algorithmString string
	signatureComponents := strings.Split(signature, ",")
	for _, component := range signatureComponents {
		kv := strings.SplitN(strings.TrimSpace(component), "=", 2)
		if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), "algorithm") {
			algorithmString = kv[1]
			break
		}
	}
	algorithmString = strings.Trim(algorithmString, "\"")
	if algorithmString == "" {
		return nil, errors.New("Unable to determine algorithm to verify request")
	}

	publicKey, err := s.resolver.GetResolvedPublicKeyFromIRI(pubKeyID.String())
	if err != nil {
		return nil, errors.Wrap(err, "failed to resolve actor from IRI to fetch key")
	}

	var publicKeyActorIRI *url.URL
	if ownerProp := publicKey.GetW3IDSecurityV1Owner(); ownerProp != nil {
		publicKeyActorIRI = ownerProp.Get()
	}

	if publicKeyActorIRI == nil {
		return nil, errors.New("public key has no owner")
	}

	if !strings.EqualFold(pubKeyID.Host, publicKeyActorIRI.Host) {
		return nil, fmt.Errorf("public key host does not match key owner host")
	}

	// Test to see if the actor is in the list of blocked federated domains.
	if s.isBlockedDomain(publicKeyActorIRI.Hostname()) {
		return nil, errors.New("domain is blocked")
	}

	// If actor is specifically blocked, then fail validation.
	if blocked, err := s.isBlockedActor(publicKeyActorIRI); err != nil || blocked {
		return nil, err
	}

	if err := s.resolver.ConfirmKeyOwner(publicKey, pubKeyID, publicKeyActorIRI); err != nil {
		return nil, err
	}

	key, err := apmodels.GetPublicKeyPem(publicKey)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get public key PEM")
	}
	block, _ := pem.Decode([]byte(key))
	if block == nil {
		log.Errorln("failed to parse PEM block containing the public key")
		return nil, errors.New("failed to parse PEM block containing the public key")
	}

	parsedKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		log.Errorln("failed to parse DER encoded public key: " + err.Error())
		return nil, errors.Wrap(err, "failed to parse DER encoded public key")
	}

	algos := []httpsig.Algorithm{
		httpsig.Algorithm(algorithmString), // try stated algorithm first then other common algorithms
		httpsig.RSA_SHA256,                 // <- used by almost all fedi software
		httpsig.RSA_SHA512,
	}

	// The verifier will verify the Digest in addition to the HTTP signature
	triedAlgos := make(map[httpsig.Algorithm]error)
	for _, algorithm := range algos {
		if _, tried := triedAlgos[algorithm]; !tried {
			err := verifier.Verify(parsedKey, algorithm)
			if err == nil {
				// Bound replay of captured, validly-signed requests: a replayed
				// capture carries its original (signed) Date, so reject ones
				// outside a tolerance window.
				if dateErr := requestDateWithinTolerance(request); dateErr != nil {
					return nil, dateErr
				}
				return publicKeyActorIRI, nil
			}
			triedAlgos[algorithm] = err
		}
	}

	return nil, fmt.Errorf("http signature verification error(s) for: %s: %+v", pubKeyID.String(), triedAlgos)
}

func (s *Service) isBlockedDomain(domain string) bool {
	blockedDomains := s.configRepository.GetBlockedFederatedDomains()

	for _, blockedDomain := range blockedDomains {
		if strings.Contains(domain, blockedDomain) {
			return true
		}
	}

	return false
}

func (s *Service) isBlockedActor(actorIRI *url.URL) (bool, error) {
	blockedactor, err := s.followers.GetByIRI(actorIRI.String())

	if blockedactor != nil && blockedactor.DisabledAt != nil {
		return true, errors.Wrap(err, "remote actor is blocked")
	}

	return false, nil
}
