#!/bin/sh
# Player programs may talk to this machine (the colony's services listen on
# localhost) but never to the internet: block the player user's outbound
# traffic on every interface except loopback, then start the game.
set -e
if iptables -C OUTPUT -m owner --uid-owner 10001 ! -o lo -j REJECT 2>/dev/null \
  || iptables -A OUTPUT -m owner --uid-owner 10001 ! -o lo -j REJECT; then
  ip6tables -C OUTPUT -m owner --uid-owner 10001 ! -o lo -j REJECT 2>/dev/null \
    || ip6tables -A OUTPUT -m owner --uid-owner 10001 ! -o lo -j REJECT || true
  echo "player network: loopback only"
else
  echo "WARNING: could not block the player user's network (iptables needs NET_ADMIN)" >&2
fi
exec orbital "$@"
