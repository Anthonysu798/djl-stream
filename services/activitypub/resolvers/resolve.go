package resolvers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"code.superseriousbusiness.org/activity/streams"
	"code.superseriousbusiness.org/activity/streams/vocab"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/activitypub/apmodels"
	"github.com/Anthonysu798/djl-stream/utils"
)

// Resolve will translate a raw ActivityPub payload and fire the callback associated with that activity type.
func (r *Resolver) Resolve(c context.Context, data []byte, callbacks ...interface{}) error {
	jsonResolver, err := streams.NewJSONResolver(callbacks...)
	if err != nil {
		// Something in the setup was wrong. For example, a callback has an
		// unsupported signature and would never be called
		return err
	}

	var jsonMap map[string]interface{}
	if err = json.Unmarshal(data, &jsonMap); err != nil {
		return err
	}

	log.Debugln("Resolving payload...", string(data))

	// The createCallback function will be called.
	err = jsonResolver.Resolve(c, jsonMap)
	if err != nil && !streams.IsUnmatchedErr(err) {
		// Something went wrong
		return err
	} else if streams.IsUnmatchedErr(err) {
		// Everything went right but the callback didn't match or the ActivityStreams
		// type is one that wasn't code generated.
		log.Debugln("No match: ", err)
	}

	return nil
}

// ResolveIRI will resolve an IRI and call the correct callback for the resolved type.
// Uses a retryable HTTP client for resilience against transient failures.
func (r *Resolver) ResolveIRI(c context.Context, iri string, callbacks ...interface{}) error {
	return r.resolveIRI(c, utils.GetRetryableHTTPClient(), iri, callbacks...)
}

func (r *Resolver) resolveIRI(c context.Context, client *http.Client, iri string, callbacks ...interface{}) error {
	log.Debugln("Resolving", iri)

	// Guard against SSRF: never resolve an IRI that points at an internal or
	// loopback address. This covers all resolution, including the signing key
	// (keyId) fetched while verifying unauthenticated inbound requests, so a
	// crafted keyId/actor cannot make us reach internal services. The
	// retryable client additionally re-validates each redirect hop.
	parsedIRI, err := url.Parse(iri)
	if err != nil {
		return errors.Wrap(err, "unable to parse IRI for resolution")
	}
	if utils.IsHostnameInternal(parsedIRI.Hostname()) {
		return errors.Errorf("refusing to resolve internal address: %s", iri)
	}

	req, err := http.NewRequestWithContext(c, http.MethodGet, iri, nil)
	if err != nil {
		return errors.Wrap(err, "unable to build resolution request")
	}
	req.Header.Set("Accept", "application/activity+json, application/ld+json")

	actor := r.builder.MakeLocalIRIForAccount(r.configRepository.GetDefaultFederationUsername())
	if err := r.signer.SignRequest(req, nil, actor); err != nil {
		return err
	}

	response, err := client.Do(req)
	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode >= 300 {
		return errors.New("request failed with status: " + response.Status)
	}

	// Cap the response size to avoid memory exhaustion from a hostile peer.
	const maxResolveResponseBytes = 1 << 20 // 1 MiB
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResolveResponseBytes))
	if err != nil {
		return err
	}

	return r.Resolve(c, data, callbacks...)
}

// GetResolvedActorFromActorProperty resolve an external actor property to a
// fully populated internal actor representation.
// Returns an error if the actor cannot be resolved or is missing required fields.
func (r *Resolver) GetResolvedActorFromActorProperty(actor vocab.ActivityStreamsActorProperty) (apmodels.ActivityPubActor, error) {
	var apActor apmodels.ActivityPubActor

	if actor == nil || actor.Empty() || actor.Len() == 0 || actor.At(0) == nil {
		return apActor, errors.New("actor property is empty or nil")
	}

	// Explicitly use only the first actor that might be listed.
	actorObjectOrIRI := actor.At(0)
	var actorEntity apmodels.ExternalEntity

	// If the actor is an unresolved IRI then we need to resolve it.
	if actorObjectOrIRI.IsIRI() {
		iri := actorObjectOrIRI.GetIRI()
		if iri == nil {
			return apActor, errors.New("actor IRI is nil despite IsIRI() returning true")
		}
		return r.GetResolvedActorFromIRI(iri.String())
	}

	if actorObjectOrIRI.IsActivityStreamsPerson() {
		actorEntity = actorObjectOrIRI.GetActivityStreamsPerson()
	} else if actorObjectOrIRI.IsActivityStreamsService() {
		actorEntity = actorObjectOrIRI.GetActivityStreamsService()
	} else if actorObjectOrIRI.IsActivityStreamsApplication() {
		actorEntity = actorObjectOrIRI.GetActivityStreamsApplication()
	} else {
		return apActor, errors.New("unrecognized external ActivityPub type: " + actorObjectOrIRI.Name())
	}

	// Convert the external AP entity into an internal actor representation.
	// NewActivityPubActorFromEntity validates that required fields (ActorIri, Inbox) are present.
	apa, err := apmodels.NewActivityPubActorFromEntity(actorEntity)
	if err != nil {
		return apActor, errors.Wrap(err, "failed to create actor from entity")
	}

	return *apa, nil
}

// GetResolvedPublicKeyFromIRI fetches the public key with an IRI, from a
// document of its own or from that of the actor it belongs to.
func (r *Resolver) GetResolvedPublicKeyFromIRI(publicKeyIRI string) (vocab.W3IDSecurityV1PublicKey, error) {
	return r.fetchPublicKey(publicKeyIRI, publicKeyIRI)
}

// ConfirmKeyOwner checks that a key belongs to the owner it names. Anyone who
// can put a file on a server can publish a key there that names another user
// of the server, so the owner has to list the key as well.
func (r *Resolver) ConfirmKeyOwner(key vocab.W3IDSecurityV1PublicKey, publicKeyIRI, owner *url.URL) error {
	document := *publicKeyIRI
	document.Fragment, document.RawFragment = "", ""
	if sameIRI(&document, owner) {
		// The key came from the document of the owner.
		return nil
	}

	listed, err := r.fetchPublicKey(owner.String(), publicKeyIRI.String())
	if err != nil {
		return errors.Wrap(err, "the owner of the key does not list it")
	}
	listedPEM, err := apmodels.GetPublicKeyPem(listed)
	if err != nil {
		return err
	}
	keyPEM, err := apmodels.GetPublicKeyPem(key)
	if err != nil {
		return err
	}
	if strings.TrimSpace(listedPEM) != strings.TrimSpace(keyPEM) {
		return errors.New("the owner lists another key with the same id")
	}
	return nil
}

// fetchPublicKey fetches a document, which can be an actor or a key, and
// returns the key in it that has the given IRI. It stays on one host, because
// a key speaks for the users of the host it was asked for.
func (r *Resolver) fetchPublicKey(documentIRI, publicKeyIRI string) (vocab.W3IDSecurityV1PublicKey, error) {
	wanted, err := url.Parse(publicKeyIRI)
	if err != nil {
		return nil, errors.Wrap(err, "unable to parse the IRI of a public key")
	}

	var found vocab.W3IDSecurityV1PublicKey
	check := func(key vocab.W3IDSecurityV1PublicKey) {
		if id := key.GetJSONLDId(); found == nil && id != nil && id.IsIRI() && sameIRI(id.Get(), wanted) {
			found = key
		}
	}
	checkAll := func(keys vocab.W3IDSecurityV1PublicKeyProperty) {
		if keys == nil {
			return
		}
		for iter := keys.Begin(); iter != keys.End(); iter = iter.Next() {
			if iter.IsW3IDSecurityV1PublicKey() {
				check(iter.Get())
			}
		}
	}

	err = r.resolveIRI(context.Background(), utils.GetSameHostHTTPClient(), documentIRI,
		func(_ context.Context, person vocab.ActivityStreamsPerson) error {
			checkAll(person.GetW3IDSecurityV1PublicKey())
			return nil
		},
		func(_ context.Context, service vocab.ActivityStreamsService) error {
			checkAll(service.GetW3IDSecurityV1PublicKey())
			return nil
		},
		func(_ context.Context, app vocab.ActivityStreamsApplication) error {
			checkAll(app.GetW3IDSecurityV1PublicKey())
			return nil
		},
		func(_ context.Context, key vocab.W3IDSecurityV1PublicKey) error {
			check(key)
			return nil
		},
	)
	if err != nil {
		return nil, errors.Wrap(err, "error resolving public key "+publicKeyIRI)
	}
	if found == nil {
		return nil, errors.Errorf("%s does not have a public key with the id %s", documentIRI, publicKeyIRI)
	}
	return found, nil
}

// sameIRI compares two IRIs. The case of the scheme and the host does not
// matter, everything else does.
func sameIRI(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host) &&
		a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery && a.Fragment == b.Fragment
}

// GetResolvedActorFromIRI will resolve an IRI string to a fully populated actor.
// Returns an error if the actor cannot be resolved or is missing required fields.
func (r *Resolver) GetResolvedActorFromIRI(personOrServiceIRI string) (apmodels.ActivityPubActor, error) {
	var resolveErr error
	var apActor apmodels.ActivityPubActor
	resolved := false

	personCallback := func(c context.Context, person vocab.ActivityStreamsPerson) error {
		apa, e := apmodels.NewActivityPubActorFromEntity(person)
		if e != nil {
			return e
		}
		apActor = *apa
		resolved = true
		return nil
	}

	serviceCallback := func(c context.Context, service vocab.ActivityStreamsService) error {
		apa, e := apmodels.NewActivityPubActorFromEntity(service)
		if e != nil {
			return e
		}
		apActor = *apa
		resolved = true
		return nil
	}

	applicationCallback := func(c context.Context, app vocab.ActivityStreamsApplication) error {
		apa, e := apmodels.NewActivityPubActorFromEntity(app)
		if e != nil {
			return e
		}
		apActor = *apa
		resolved = true
		return nil
	}

	if e := r.ResolveIRI(context.Background(), personOrServiceIRI, personCallback, serviceCallback, applicationCallback); e != nil {
		resolveErr = errors.Wrap(e, "error resolving actor from IRI")
	}

	if !resolved && resolveErr == nil {
		resolveErr = errors.New("failed to resolve actor from IRI: " + personOrServiceIRI)
	}

	return apActor, resolveErr
}
