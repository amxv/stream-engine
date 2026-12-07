#!/bin/sh
# Runs in a new managed worktree root. Copies local-only env files from the main checkout.
set -e
main="$(git worktree list --porcelain | awk 'NR==1{print $2}')"
for f in .env.local config.local.json; do
  if [ -f "$main/$f" ] && [ ! -e "$f" ]; then cp "$main/$f" "$f"; fi
done
