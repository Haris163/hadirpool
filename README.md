# HadirPool — show up, get paid back

Anti-no-show RSVP deposits for real-world meetups, run entirely in one
[Gno.land](https://gno.land) realm. Built for the **Gnome Tavern Hackathon**
(DoraHacks, submissions close **18 Dec 2026, 01:00 UTC / 08:00 WIB**).
Unofficial project — not affiliated with Gno.land or DoraHacks.

**Live deployment (Onyx testnet):** _TODO after deploy — paste the gnoweb URL here_
`https://onyx.testnets.gno.land/r/<deployer-address>/hadirpool`

## The problem

Free meetups, classes and community events routinely lose 30–50% of RSVPs to
no-shows. Organizers overbook, waste food and rooms, and people who would
actually come get turned away by a "full" list of ghosts.

## How HadirPool fixes it

An RSVP costs a small **refundable deposit**, locked in the realm — never in
the organizer's wallet:

1. **Organizer** creates an event: deposit (ugnot), capacity, RSVP window and
   check-in window (in blocks — Gno has no wall-clock API).
2. **Attendees** RSVP by sending exactly the deposit. It is escrowed by the
   realm. Changed your mind before the RSVP deadline? `CancelRSVP` refunds
   you in full.
3. **At the door**, the organizer checks attendees in with `CheckIn`.
4. **After the check-in window**, anyone calls `Settle`. Checked-in attendees
   automatically receive their deposit back **plus an equal share of the
   no-show deposits**. Division dust (a few ugnot) goes to the organizer.
   If *nobody* checked in, the event is treated as failed and **everyone is
   refunded in full** — the organizer can never profit from a dead event.

Showing up is strictly better than not showing up, capacity is real, and no
human custodies the money at any point.

### Worked example

Deposit 1 GNOT, 3 RSVPs, 2 people show up:

| Person | Paid | Receives at settle | Net |
|---|---|---|---|
| Ana (showed up) | 1 GNOT | 1 + 0.5 GNOT | **+0.5 GNOT** |
| Budi (showed up) | 1 GNOT | 1 + 0.5 GNOT | **+0.5 GNOT** |
| Citra (no-show) | 1 GNOT | 0 | −1 GNOT |

## Realm API (`realm/hadirpool.gno`)

| Function | Who | Coins | Effect |
|---|---|---|---|
| `CreateEvent(title, depositUgnot, capacity, rsvpBlocks, checkinBlocks) int` | anyone | none | opens an event, returns its ID |
| `RSVP(eventID, name)` | anyone | exactly the deposit (`-send`) | locks your deposit |
| `CancelRSVP(eventID)` | attendee | none | full refund, before RSVP deadline |
| `CheckIn(eventID, attendee)` | organizer | none | marks attendance |
| `CancelEvent(eventID)` | organizer | none | refunds everyone, before RSVP deadline |
| `Settle(eventID)` | anyone | none | pays out after check-in window |
| `Render(path)` | gnoweb | — | public board; `/event/<id>` for attendee list |
| `EventSummary(id)`, `EventCount()`, `TotalHeldUgnot()` | anyone | — | read-only views |

Limits: capacity ≤ 200/event, deposit 0.001–100 GNOT, windows ≤ 2,000,000
blocks, titles/names sanitized for Markdown rendering.

### Payment safety

Follows the documented Gno pattern: payable entry points require a direct
user call (`cur.Previous().IsUserCall()`) **before** reading
`unsafe.OriginSend()`, so an intermediate realm or `maketx run` script cannot
fake a deposit. Non-payable entry points reject attached coins so funds can
never get stuck. All state changes are final before any banker send
(checks-effects-interactions), and payouts use a `BankerTypeRealmSend`
banker, which can only spend this realm's own balance.

## Repository layout

```
realm/    the Gno realm (hadirpool.gno, render.gno, hadirpool_test.gno, gnomod.toml)
mirror/   pure-Go mirror of the identical rules + full state-machine tests
web/      single-file interactive demo (open index.html; simulates the flow)
scripts/  deploy.sh — Onyx testnet deploy + demo calls (fill in your key)
docs/     RULES-VERIFIED.md — hackathon rules as verified, with sources
ENTRY.md  DoraHacks submission text + checklist
```

## Run the tests

Go mirror (full state machine: settle, dust, refunds, capacity, guards):

```sh
cd mirror && go test -v ./...
```

Gno realm (pure-logic tests; needs the Gno toolchain v1.8.x):

```sh
cd realm && gno fmt ./... && gno lint ./... && gno test -v .
```

Install the toolchain (Linux/macOS; Windows via WSL):

```sh
curl -fsSL https://raw.githubusercontent.com/gnolang/gno/master/misc/install.sh | sh -s -- --version v1.8.0
export PATH="$PATH:$HOME/.gno/bin"
```

## Deploy to Onyx testnet

Testnet only for the hackathon submission — do **not** deploy to mainnet.

1. Create a **testnet-only** key (never reuse a key holding real funds) and
   back up the mnemonic offline:
   `gnokey add hadir` then `gnokey list` → your `g1…` address.
2. Get test GNOT from the faucet (pick **Onyx**):
   https://faucet.gno.land
3. Point `realm/gnomod.toml` at your namespace:
   `module = "gno.land/r/<your-g1-address>/hadirpool"`
   (A realm path is immutable — deploy once, after tests pass. A new version
   needs a new path, e.g. `hadirpool2`.)
4. Run `scripts/deploy.sh` (it simulates first, then broadcasts `addpkg`).
   Chain `onyx-1`, RPC `https://rpc.onyx.testnets.gno.land:443`.
   Gas fee must be in `ugnot`; storage deposit is 100 ugnot/byte.
5. Browse it: `https://onyx.testnets.gno.land/r/<your-g1-address>/hadirpool`

Then run the demo flow in `scripts/deploy.sh` (create event → 2 RSVPs →
check in 1 → settle) so the live page shows a real settled event for judges.

## Roadmap (retention phase, if selected)

- Mainnet deploy + monthly releases; QR-code check-in links for organizers
- Organizer reputation (events held, show-up rate) as a public realm view
- Recurring events / season passes for weekly classes and clubs
- Optional charity sink for no-show pools instead of attendee shares

## License

MIT — see `LICENSE`.
