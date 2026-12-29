#!/bin/sh
# Hands the certificate of the site and its key to the container "rtmps", which
# strangers talk to, and nothing else of what Caddy keeps. Looks for a renewed one
# every minute. Runs in the container "rtmps-certificate", which has no network.

set -eu
umask 077

source=/caddy/caddy/certificates/$CERTIFICATE_ISSUER/$DOMAIN/$DOMAIN
target=/certificate/site.pem

# This container may not read what belongs to another user, not even as root, so it
# keeps what it handed over.
hand_over() {
	[ -s "$source.crt" ] && [ -s "$source.key" ] || return 0
	cat "$source.crt" "$source.key" >/tmp/first || return 1
	cmp -s /tmp/first /tmp/handed-over && return 0
	# Caddy writes one after the other. What stays the same for a moment is a pair.
	sleep 3
	cat "$source.crt" "$source.key" >/tmp/second || return 1
	cmp -s /tmp/first /tmp/second || return 0

	# 101 is the user that nginx runs as.
	rm -f "$target.next" && cp /tmp/second "$target.next" && chmod 400 "$target.next" &&
		chown 101:101 "$target.next" && mv "$target.next" "$target" || return 1
	mv /tmp/second /tmp/handed-over
	echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) rtmps has a new certificate."
}

# nginx's image asks to stop with QUIT.
trap 'exit 0' TERM INT QUIT
while true; do
	hand_over || echo "The certificate could not be handed over. Trying again in a minute." >&2
	# A wait can be interrupted, so that the container stops at once.
	sleep 60 &
	wait
done
