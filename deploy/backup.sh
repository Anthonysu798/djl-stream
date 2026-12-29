#!/bin/sh
# Copies the database, the pictures and the files of plugins to the restic
# repository, encrypted. Runs in the containers "backup" and "restore".
#
#   backup.sh             now and then every BACKUP_EVERY
#   backup.sh once        now
#   backup.sh restore     the latest copy into /data, or: restore <snapshot>
#   backup.sh <anything>  passed on to restic, such as: snapshots

set -eu

say() {
	echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*"
}

arguments=$#
stop() {
	say "$1" >&2
	# A container that restarts at once would fill the log.
	[ "$arguments" -gt 0 ] || sleep 60
	exit 1
}

# A secret can also be in a file, which docker inspect does not show.
for name in RESTIC_PASSWORD AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY; do
	eval "value=\${$name:-} file=\${${name}_FILE:-}"
	unset "${name}_FILE"
	[ -n "$file" ] || continue
	[ -z "$value" ] || stop "Set $name or ${name}_FILE in .env, not both."
	value="$(cat "$file")" || stop "The file of ${name}_FILE is missing or can't be read. It has to belong to the user 101."
	export "$name=$value"
done

for name in RESTIC_REPOSITORY RESTIC_PASSWORD; do
	eval "value=\${$name:-}"
	[ -n "$value" ] || stop "$name is not set in .env"
done

# Makes the repository the first time. 10 is the answer of restic when there is
# none. With any other problem, such as a wrong key, nothing is made.
prepare() {
	status=0
	restic cat config >/dev/null 2>/tmp/error || status=$?
	case $status in
		0) ;;
		10) restic init ;;
		*)
			cat /tmp/error >&2
			return 1
			;;
	esac
}

# The database file itself changes while it is read. The server writes a complete
# copy to /data/backup every hour, and that is what goes along.
backup() {
	# First, so that a wrong key shows right away and not after an hour. restic tries
	# an address that does not answer for a quarter of an hour without a word.
	say "Opening the storage."
	prepare || return 1

	database=/data/backup/djl-stream-db.bak
	if [ ! -s "$database" ]; then
		say "The server has not written a copy of its database yet. It does so every hour." >&2
		return 1
	fi
	# A broken copy would only be noticed when it is needed.
	if ! gzip -t "$database"; then
		say "The copy of the database is not complete, or is being written right now." >&2
		return 1
	fi
	# Only takes away what a run that was cut off left behind.
	restic unlock >/dev/null || return 1

	# Without --host, every new container would be another machine to restic.
	restic backup --host djl-stream --tag djl-stream /data \
		--exclude '/data/*.db*' \
		--exclude '/data/backup/djl-stream-db-*.bak' --exclude '/data/backup/*.tmp' --exclude /data/backup/before-upgrade \
		--exclude /data/channels --exclude /data/hls --exclude /data/tmp \
		--exclude /data/logs --exclude /data/metrics --exclude /data/recordings || return 1
	restic forget --host djl-stream --tag djl-stream --group-by host,tags \
		--keep-last 1 --keep-within "$BACKUP_KEEP" --prune || return 1

	if [ -n "$(find "$database" -mmin +150)" ]; then
		say "The copy of the database is older than two hours. Is the server running?" >&2
		return 1
	fi
	say "The backup is complete."
}

case "${1:-}" in
	'')
		while true; do
			if backup; then
				if [ -n "$BACKUP_PING_URL" ]; then
					wget -q -T 20 -O /dev/null "$BACKUP_PING_URL" || say "BACKUP_PING_URL does not answer." >&2
				fi
				sleep "$BACKUP_EVERY" &
			else
				say "The backup failed. Trying again in 15 minutes." >&2
				sleep 15m &
			fi
			# A wait can be interrupted, so that the container stops at once.
			trap 'exit 0' TERM INT
			wait
		done
		;;
	once)
		backup
		;;
	restore)
		if [ -n "$(find /data -maxdepth 1 -name '*.db')" ]; then
			say "There is a database in the volume. This only restores into an empty one, see docs/deploy.md." >&2
			exit 1
		fi
		restic restore "${2:-latest}:/data" --host djl-stream --target /data
		say "The files are back. Now restore the database from data/backup/djl-stream-db.bak."
		;;
	*)
		exec restic "$@"
		;;
esac
