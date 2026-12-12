#!/bin/sh
# Migrate, create the local accounts, then start the dev processes.
set -eu
cd /app

# The repo is bind-mounted. Running as root leaves node_modules and the Air
# binaries owned by root, and the host user can no longer update them.
if [ "$(id -u)" -eq 0 ]; then
	uid=$(stat -c '%u' /app)
	gid=$(stat -c '%g' /app)
	if [ "$uid" != 0 ]; then
		mkdir -p /go/build-cache /go/pkg/mod /go/pkg/sumdb /pnpm/store /tmp/devhome
		# The module cache lives on a volume. The checksum database does not,
		# and a fresh container leaves it owned by root.
		chown -R "$uid:$gid" /go/pkg/sumdb /tmp/devhome
		if [ "$(stat -c '%u' /go/pkg/mod)" != "$uid" ] || [ "$(stat -c '%u' /go/build-cache)" != "$uid" ] || [ "$(stat -c '%u' /pnpm/store)" != "$uid" ]; then
			chown -R "$uid:$gid" /go/build-cache /go/pkg/mod /pnpm/store
		fi
		if [ -d node_modules ] && [ -n "$(find node_modules -user root -print -quit)" ]; then
			chown -R "$uid:$gid" node_modules
		fi
		for dir in storage/framework/air storage/framework/air-queue storage/framework/air-schedule; do
			if [ -e "$dir" ]; then
				chown -R "$uid:$gid" "$dir"
			fi
		done
		if [ -e public/hot ]; then
			chown "$uid:$gid" public/hot
		fi
		if ! getent group "$gid" >/dev/null 2>&1; then
			groupadd --gid "$gid" dev
		fi
		if ! getent passwd "$uid" >/dev/null 2>&1; then
			useradd --uid "$uid" --gid "$gid" --no-create-home --home-dir /tmp/devhome --shell /bin/sh dev
		fi
		chown "$uid:$gid" /tmp/devhome
		export HOME=/tmp/devhome
		exec setpriv --reuid="$uid" --regid="$gid" --init-groups --inh-caps=-all "$0"
	fi
fi

go run . migrate
go run . dev:users

# The pnpm store is a volume, so a later start reuses what this downloaded.
pnpm install --frozen-lockfile
exec pnpm dev
