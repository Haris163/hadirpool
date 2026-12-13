#!/usr/bin/env bash
# HadirPool — deploy to Gno.land Onyx testnet + run a demo flow.
# Testnet only. Fill in KEY and ADDR first. A realm path is immutable:
# deploy once, after `gno test` passes. New version = new path (hadirpool2).
set -euo pipefail

KEY="${KEY:-hadir}"                 # gnokey key name (testnet-only key!)
ADDR="${ADDR:-g1REPLACE_ME}"        # your g1... address from `gnokey list`
PKG="gno.land/r/${ADDR}/hadirpool"
REMOTE="https://rpc.onyx.testnets.gno.land:443"
CHAIN="onyx-1"
cd "$(dirname "$0")/../realm"

echo "== 0. Sanity: module path must match deploy path =="
grep -q "module = \"${PKG}\"" gnomod.toml || {
  echo "Edit realm/gnomod.toml to: module = \"${PKG}\""; exit 1; }

echo "== 1. Test =="
gno fmt ./...
gno lint ./...
gno test -v .

echo "== 2. Balance (need faucet GNOT first: https://faucet.gno.land , pick Onyx) =="
gnokey query "bank/balances/${ADDR}" -remote "$REMOTE"

echo "== 3. Simulate deploy (sizes gas; fee must be ugnot, floor 1ugnot/1000 gas) =="
gnokey maketx addpkg -pkgpath "$PKG" -pkgdir . \
  -gas-wanted 100000000 -gas-fee 100000ugnot -max-deposit 20000000ugnot \
  -chainid "$CHAIN" -remote "$REMOTE" -simulate only "$KEY"

echo "== 4. Broadcast deploy (adjust gas from simulation output) =="
gnokey maketx addpkg -pkgpath "$PKG" -pkgdir . -broadcast \
  -gas-wanted 100000000 -gas-fee 100000ugnot -max-deposit 20000000ugnot \
  -chainid "$CHAIN" -remote "$REMOTE" "$KEY"

echo "Live page: https://onyx.testnets.gno.land/r/${ADDR}/hadirpool"
echo
echo "== 5. Demo flow (run manually; short windows so it settles on camera) =="
cat <<EOF
# Create event (deposit 1 GNOT, capacity 3, RSVP 200 blocks, check-in 200 blocks)
gnokey maketx call -pkgpath "$PKG" -func CreateEvent \\
  -args "Jakarta Gno Meetup" -args 1000000 -args 3 -args 200 -args 200 \\
  -gas-fee 10000ugnot -gas-wanted 10000000 -chainid $CHAIN -remote $REMOTE -broadcast $KEY

# RSVP (attach exactly the deposit) — repeat from other keys for Ana/Budi/Citra
gnokey maketx call -pkgpath "$PKG" -func RSVP -args 1 -args "Ana" \\
  -send 1000000ugnot \\
  -gas-fee 10000ugnot -gas-wanted 10000000 -chainid $CHAIN -remote $REMOTE -broadcast $KEY

# Check in (organizer key; attendee = their g1 address)
gnokey maketx call -pkgpath "$PKG" -func CheckIn -args 1 -args <attendee-g1> \\
  -gas-fee 10000ugnot -gas-wanted 10000000 -chainid $CHAIN -remote $REMOTE -broadcast $KEY

# After settleAfter height passes, anyone settles
gnokey maketx call -pkgpath "$PKG" -func Settle -args 1 \\
  -gas-fee 10000ugnot -gas-wanted 10000000 -chainid $CHAIN -remote $REMOTE -broadcast $KEY
EOF
