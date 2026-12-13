# DoraHacks entry — HadirPool (Gnome Tavern Hackathon)

Deadline: **Friday 18 Dec 2026, 08:00 WIB** (01:00 UTC). Submit by 17 Dec evening WIB.

## BUIDL fields (copy-paste)

**Project name:** HadirPool

**One-liner:** Anti-no-show RSVP deposits for meetups — show up, get your
deposit back plus a share of the no-show pool.

**Description:**

Free meetups lose 30–50% of RSVPs to no-shows, so organizers overbook and
real attendees get turned away. HadirPool makes an RSVP cost a small
refundable deposit, escrowed entirely by a Gno realm — never by the
organizer. Attendees lock the deposit to RSVP (full refund if they cancel
before the deadline), the organizer checks people in at the door, and after
the check-in window anyone can settle: checked-in attendees automatically
receive their deposit back plus an equal share of the no-show deposits. If
nobody checks in, everyone is refunded in full, so an organizer can never
profit from a dead event. The realm renders a public event board on gnoweb,
follows the documented Gno payment-safety pattern (direct user call +
OriginSend verification, checks-effects-interactions, realm-only banker),
and ships with a pure-Go mirror of the identical rules covered by
state-machine tests (settle math, dust, refunds, capacity, guards).

**Track/category:** dApp / realm (no required theme). Tags: Go, Blockchain,
Smart Contracts, Social.

**Tech:** Gno realm (v1.8.x toolchain), gnoweb Render board, gnokey CLI,
pure-Go test mirror, single-file HTML demo.

**Links to fill in before submitting:**
- Live deployment (Onyx): https://onyx.testnets.gno.land/r/<deployer-address>/hadirpool
- Public repo: <github-url>
- Demo video: <video-url>

## Demo video script (target ≤ 3 minutes, screen recording)

1. (0:00) Hook: "Half the people who RSVP to free meetups never show up.
   HadirPool fixes that with a refundable deposit — on Gno.land."
2. (0:15) Open the live gnoweb realm page. Show the event board.
3. (0:30) Create an event (Actions tab or gnokey): "Jakarta Gno Meetup",
   deposit 1 GNOT, capacity 3. Show it appear on the board.
4. (0:50) RSVP from two more wallets (Ana, Budi) + one no-show (Citra).
   Show deposits locked: TotalHeld = 3 GNOT.
5. (1:20) Check in Ana and Budi at the "door". Citra doesn't come.
6. (1:40) After the check-in window, call Settle. Show balances: Ana and
   Budi each got 1.5 GNOT back; Citra's deposit funded their bonus.
7. (2:10) Show the safety rules in README (direct-call guard, no custody,
   nobody-checked-in = full refunds) and the test output.
8. (2:40) Close: "Show up, get paid back. HadirPool, live on Onyx testnet."

Record with short block windows (e.g. rsvpBlocks/checkinBlocks small enough
to settle on camera), or pre-run the flow and show the settled event.

## Submission checklist

Done by agent (in this folder):
- [x] Gno realm source + Render board + pure-logic Gno tests (`realm/`)
- [x] Go mirror of identical rules + state-machine tests (`mirror/`)
- [x] README, LICENSE, interactive web demo, deploy script
- [x] Rules verified as far as publicly accessible (`docs/RULES-VERIFIED.md`)

Agent can do these after Haris says Ya (public repo is under his GitHub name):
- [ ] Create a public GitHub repo under Haris163 and push this folder
- [ ] Install Gno toolchain, create testnet key, get Onyx faucet GNOT
      (stop and report exact blocker if captcha/login blocks it;
      never ask for seed/private key): https://faucet.gno.land
- [ ] Compile + deploy realm to Onyx (`scripts/deploy.sh`), run the demo
      flow, paste the live URL into README + BUIDL

Only Haris can do these:
- [ ] Confirm on the official page that Indonesia is not excluded and AI
      assistance is not banned (full terms were not readable by the agent —
      see docs/RULES-VERIFIED.md):
      https://dorahacks.io/hackathon/gnome-tavern/detail
- [ ] Create DoraHacks account + register for the hackathon:
      https://dorahacks.io/hackathon/gnome-tavern/detail
- [ ] Record + upload demo video (script above), paste URL into BUIDL
- [ ] Submit the BUIDL before **18 Dec 2026 08:00 WIB**
- [ ] If selected as a winner (~21 Dec): complete KYC by 22 Dec so payout
      (23–24 Dec, in GNOT at market price) is not delayed
