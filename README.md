# Usetix CLI

A fast, scriptable command-line client for the [Usetix](https://www.usetix.io)
`/api/v1` JSON API.

The CLI uses [Cobra](https://github.com/spf13/cobra) for its command surface,
[Basecamp's shared CLI toolkit](https://github.com/basecamp/cli) for profiles,
credentials, structured output, and surface snapshots, and
[Lip Gloss](https://github.com/charmbracelet/lipgloss) for terminal presentation.
It stays a thin client: authorization, validation, and business rules remain in
the Usetix application. Your account ID is discovered automatically once per
invocation via `GET /api/v1/integrations/me`.

## Install

With Homebrew:

```sh
brew install gobijan/tap/usetix
```

With Go:

```sh
go install github.com/gobijan/usetix-cli/cmd/usetix@latest
```

Or download the binary for your platform from the
[latest release](https://github.com/gobijan/usetix-cli/releases/latest) and put
it on your `PATH`.

From a checkout:

```sh
make install
```

Production uses `https://app.usetix.io`. Override it with `--api-url` or
`USETIX_API_URL` when targeting another Usetix installation.

## Sign in

Create an account API token under **Settings → API Tokens**, then let the CLI
validate and store it in the system keyring:

```sh
usetix auth login
usetix auth status
```

In a non-interactive environment, pipe the token or set `USETIX_TOKEN` before
running `auth login`. Tokens are never printed by the CLI.

```sh
printf '%s\n' "$USETIX_TOKEN" | usetix auth login
```

If a system keyring is unavailable, the CLI reports that it has fallen back to
a mode-`0600` credentials file. Set `USETIX_NO_KEYRING=1` to request that
fallback explicitly.

## Everyday commands

```sh
usetix tasks list --assignee me --hide-done
usetix tasks create --title "Brief the entrance team"
usetix tasks show TASK_ID

usetix events list
usetix events show summer-festival
usetix events create --title "Summer Festival" --venue-id 7 \
  --starts-at 2026-07-01T18:00:00Z --ends-at 2026-07-01T23:00:00Z \
  --sales-ends-at 2026-07-01T18:00:00Z
usetix events update summer-festival --attendee-note "Bring your ID to the entrance"
usetix events update summer-festival --attendee-note "" # Clear the note
usetix events update summer-festival --listed=false
usetix events update summer-festival --seat-map-3d --seat-map-3d-first
usetix events publish summer-festival
usetix events unpublish summer-festival
usetix events archive summer-festival --yes
usetix events unarchive summer-festival
usetix events delete summer-festival --yes
usetix events open-answers summer-festival --status uncontacted
usetix events guest-list form summer-festival
usetix events guest-list requests summer-festival

usetix customers list --query acme --marketing-only
usetix customers show 17
usetix customers update 17 --salutation ms --title Dr. --company "Acme GmbH"
usetix customers contacts list 17
usetix customers contacts show 17 91
usetix customers contacts log 17 --kind email_sent --note "Asked for the missing menu choice" \
  --event summer-festival --order abcd1234efgh5678

usetix orders list --period month --event summer-festival
usetix orders show abcd1234efgh5678
usetix orders tickets abcd1234efgh5678 --output tickets.pdf
usetix orders refund abcd1234efgh5678 --amount 5.00 --yes
usetix orders cancel abcd1234efgh5678 --yes
usetix orders resend-confirmation abcd1234efgh5678 --yes
usetix orders archive abcd1234efgh5678 --yes
usetix orders unarchive abcd1234efgh5678

usetix analytics shares
usetix analytics share --event summer-festival --expires-in 7
usetix analytics revoke 42 --yes

usetix vouchers list
usetix vouchers list --all
usetix vouchers list --query ABCD-2345-EFGH-6789 # code is sent in the request body
usetix vouchers report
usetix vouchers show q7R9mT2vX4pL8nK6
usetix vouchers retry-delivery DELIVERY_ID --yes
usetix vouchers issue --amount 50.00 --note "Offline sale"
usetix vouchers adjust q7R9mT2vX4pL8nK6 --direction debit --amount 5.00 --reason "Correction" --yes
usetix vouchers products create --name "Gift 50" --amount 50.00
usetix vouchers products create --name "Pay 50, get 75" --amount 75.00 --purchase-price 50.00
usetix vouchers products show mN9uR4pKc8xQ
usetix vouchers products update mN9uR4pKc8xQ --status active
usetix vouchers products remove-image mN9uR4pKc8xQ --yes
usetix vouchers on-site-redemption status
usetix vouchers on-site-redemption enable --yes
usetix vouchers import vouchers.csv --apply --yes

usetix profile create production --api-url https://app.usetix.io
usetix profile create local --api-url https://app.lvh.me
usetix profile use production
usetix --profile local auth login
usetix profile list
```

Voucher lists use the same opaque cursor pagination as orders: use `--limit`
and `--page` for manual paging or `--all` to fetch every match. `vouchers
import --apply --yes` applies the atomic import via `/api/v1`. Scripts that
inspect an import can call
`usetix api GET /api/v1/accounts/{account_id}/voucher-imports/IMPORT_ID`.

`orders show` prints commercial product lines separately from ticket admissions,
so mixed ticket and voucher orders remain understandable. Order search also
accepts voucher-purchase IDs and voucher codes. The detail output also shows the
customer order link. JSON order objects include `shop_url` in both list and
detail responses when provided by the server. This link opens that entire
order without login; share it only with the buyer.

`events open-answers` is the follow-up worklist for required checkout answers.
Customer interactions use `customers contacts`; an internal `note` stays in the
timeline but does not mark the customer as contacted.

`customers update` corrects a customer's salutation (`ms`, `mr`, `mx`, or
`none`), title, name, company and phone. Only the flags you pass change, and an
empty value clears a field. The email address stays as it is: it signs the
customer in to the shop and ties their orders together.

Refunds, cancellations, confirmation resends, deletions, archiving, analytics-link revocation, voucher balance changes, voucher block-state changes, voucher-delivery retries, voucher-product image removal, on-site voucher redemption changes, applied voucher imports, ticket-upgrade activation and deactivation, ticket-upgrade removal, releasing holds or putting held/off-sale places on sale, emailing a hold's buy link, booking tickets, archiving, settling or unsettling a sales point, free-page removal, discarding a waiting free page, pages designed by Usetix's AI, deleting a design version or taking one live, removing waitlist entries, sending waitlist notices, and deleting or redelivering webhooks always require `--yes`.
Profiles keep environment URLs and credentials separate. `--profile` takes
precedence over `USETIX_PROFILE` and the default profile.

## Shared tasks

Use task public IDs from `list` and assignee membership IDs from `people`:

```sh
usetix tasks list --event october-party --assignee me --hide-done
usetix tasks people --event october-party
usetix tasks create --title "Confirm the door briefing" --event october-party --assignee 42 --due 2026-10-24
usetix tasks show TASK_ID
usetix tasks update TASK_ID --description "Meet at 18:00" --lock-version 0
usetix tasks move TASK_ID --status in_progress --before NEXT_TASK_ID --lock-version 1
usetix tasks comment TASK_ID --body "Entrance team confirmed."
usetix tasks comments TASK_ID
usetix tasks move TASK_ID --status done --lock-version 2
usetix tasks archive TASK_ID --lock-version 4
usetix tasks list --archived
usetix tasks restore TASK_ID --lock-version 5
usetix tasks delete TASK_ID --yes
```

Read each current `lock_version` with `show` before editing or moving; the values
above are examples. Conflicts are reported without retrying the write. Optional
fields can be cleared explicitly, for example `--assignee= --due=`. Description
updates replace its complete rich text, including files. Omitted flags leave
fields unchanged. `--json`, `--ids-only` and `--count` work on task lists, people
and activity; JSON preserves rich HTML and attachment metadata.

Only completed tasks can be archived. Restore keeps them in Done. Deletion
requires `--yes` and removes comments and history. Personal co-organizer tokens
follow current event assignments; use an event when creating a task.

Private upload metadata and downloads use the direct API command:

```sh
usetix api POST /admin/task_uploads --data @upload-metadata.json
usetix api GET /admin/task_uploads/SIGNED_BLOB_ID --output briefing.pdf
```

Upload metadata contains a `blob` object with filename, content type, byte size
and a base64 MD5 checksum. Transfer file bytes with `PUT` to the returned
`direct_upload.url`, using its headers and an HTTP client. Do not send your
Usetix Bearer token to storage. Embed the returned `attachable_sgid` in
`<action-text-attachment sgid="..."></action-text-attachment>` HTML through
`tasks update --description` or `tasks comment --body`.

See the [Tasks API](https://www.usetix.io/docs/api/tasks/) for the upload contract.

## Complete API access

Typed commands are the friendly path. The `api` command provides immediate
access to every `/api/v1` endpoint without inventing a parallel API. `{account_id}`
in the path is substituted automatically from `GET /api/v1/integrations/me`:

```sh
usetix api GET /api/v1/integrations/me
usetix api GET /api/v1/accounts/{account_id}/orders
usetix api GET '/api/v1/accounts/{account_id}/customers/search?query=ada@example.com'
usetix api POST /api/v1/accounts/{account_id}/venues --data '{"name":"Halle 1","city":"Berlin"}'
usetix api PUT /api/v1/accounts/{account_id}/events/EVENT_ID --data @event.json
printf '%s' '{"active":false}' | usetix api PUT /api/v1/accounts/{account_id}/webhooks/WEBHOOK_ID --data -
usetix api DELETE /api/v1/accounts/{account_id}/performers/PERFORMER_ID --yes
```

Passing a retired legacy `/admin/...` path fails immediately without sending a
request and points to the matching `/api/v1` endpoint.

Non-JSON responses — CSV, XLSX, and PDF exports — download with `--output`.
A `GET` of an export authenticates with the same API token as JSON:

```sh
usetix api GET /api/v1/accounts/{account_id}/orders.csv --output orders.csv
usetix api GET /api/v1/accounts/{account_id}/events/EVENT_ID/attendees.xlsx --output attendees.xlsx
usetix api GET /api/v1/accounts/{account_id}/analytics/report.csv --output - > analytics.csv
```

The unauthenticated public shop and events endpoints live under `/api/v1/shops/{slug}`:

```sh
usetix api GET /api/v1/shops/YOUR_SHOP_SLUG --no-auth
```

`DELETE` always requires `--yes`. See [API-COVERAGE.md](API-COVERAGE.md) for the
typed-command roadmap and direct `/api/v1` coverage.

## Output contract

Interactive terminals get concise styled output. Redirected output defaults to
a stable JSON envelope. You can choose explicitly:

```text
--json, -j   stable { "ok", "data", ... } envelope
--agent      deterministic JSON for coding agents
--quiet, -q  raw JSON data
--ids-only   one resource ID per line
--count      result count only
--styled     force human-readable terminal output
```

For direct API calls, the JSON envelope also exposes the HTTP status and useful
`Location`, `ETag`, and `Link` headers under `meta`. `--quiet` remains the raw
response body.

Errors use stable codes and exit statuses for usage, not-found, authentication,
authorization, rate-limit, network, and API failures.

Generate shell completion with `usetix completion bash`, `zsh`, `fish`, or
`powershell`.

## Guest-list signup links

Use one shared link for an account-free form with name, email, companions and
the details you choose to ask. Inspect eligible ticket IDs and standing pools with
`usetix api GET /api/v1/accounts/{account_id}/events/EVENT_ID/tickets`, then create or inspect the link:

```sh
usetix events guest-list create summer-festival \
  --ticket-id 42 --enabled --approval-mode manual --max-companions 2 --capacity 50
usetix events guest-list forms summer-festival --json
usetix events guest-list form summer-festival --form-id FORM_ID --json
usetix events guest-list requests summer-festival
usetix events guest-list requests summer-festival --status approved --page 2 --json
usetix events guest-list approve summer-festival REQUEST_ID --yes
usetix events guest-list reject summer-festival REQUEST_ID --yes
usetix events guest-list configure summer-festival --form-id FORM_ID --enabled=false
usetix events guest-list configure summer-festival --form-id FORM_ID \
  --company required --phone optional --companion-names required --ask-checkout-questions
usetix events guest-list configure summer-festival --form-id FORM_ID --ask-checkout-questions=false
usetix events guest-list rotate summer-festival FORM_ID --yes
```

Use `create` for another link with its own ticket and quota; new links are enabled by default. Pass `--name Press` for an internal label or `--enabled=false` to create a closed link. `forms` returns stable IDs; select one with `--form-id` for `form`, `configure` and optionally `requests`. `rotate SLUG FORM_ID --yes` invalidates only that public URL and returns its replacement; settings, requests and issued tickets remain valid. Without `--form-id`, legacy `form`/`configure` work only while an event has at most one link; multiple links return `409`.

Name and email are always asked. `--company`, `--phone` and `--companion-names`
each take `hidden`, `optional` or `required` (`company_field`, `phone_field`,
`companion_names_field`); new links ask for the company optionally and hide the
others. Companions' names are only asked while `--max-companions` is above 0.
`--ask-checkout-questions` adds the event's order-level checkout questions
(`asks_questions`); `--ask-checkout-questions=false` stops asking them. `form`
shows these settings; approval hands the collected details to the issued guest
party.

`manual` requires organizer review; `automatic` emails complimentary QR tickets
for new valid signups immediately. Pending requests reserve no places. Approval
checks the link capacity and real ticket inventory, and sends one ticket per
person. Repeating approval does not resend tickets. Rejection sends no email.

Only supplied configuration flags are changed. `--enabled=false` stops new
signups while preserving requests and tickets. `--max-companions 0` removes
companions; `--standing-pool-id 0` clears the standing pool. The event and shop
must be published. Signup links support standard GA and standing tickets;
numbered seats use the existing manual guest-list workflow.

Guests can add companions from their own signup page. Before approval the
signup itself grows. After approval the companions wait as a `pending_addition`
on the still-`approved` request (automatic links approve them at once), and the
default `--status pending` lists these alongside new signups, shown as
`+2 waiting: Ben, Cleo`. `approve` and `reject` then decide only the added
companions: approval emails them a separate complimentary party, the request's
`order_public_id` stays unchanged, and approved additions appear in `additions`.
`party_size` counts the original signup; `total_party_size` includes approved
additions and is shown in styled output when it differs. JSON requests also
carry `phone`, `companion_names` and checkout `answers` (`id`, `label`, `type`,
`value`; the value is text, or `true`/`false` for checkboxes).

Requests return 25 per page. Pass the numeric `next_page` value to `--page` until
it is null. `--count` and `--ids-only` describe the current page; JSON also
includes the `pending_count` for the selected link (or the whole event without a filter). Review uses the exact `public_id` from
the request list. Reads require a read token; configuration and review need a
write token and follow current co-organizer event assignments.

## Development

```sh
make help       # show every supported workflow
make check      # format, modules, vet, tests, and build
make ci         # the complete gate, including race tests
make build      # write bin/usetix
make install    # install with go install
```

The public command/flag contract is stored in `.surface`. Update it only for an
intentional CLI change:

```sh
make surface-update
```

## Releasing

Releases are built by [GoReleaser](https://goreleaser.com) via GitHub Actions.
The release target runs the full local gate, requires a clean `main` that
exactly matches `origin/main`, creates the version tag, and pushes it:

```sh
make release VERSION=v0.1.4
```

The tag workflow repeats the full gate, builds binaries for macOS, Linux, and
Windows (amd64 and arm64), and publishes a GitHub Release with checksums. Use
`make release-snapshot` to exercise GoReleaser locally without publishing.

The Homebrew formula in `gobijan/homebrew-tap` is updated automatically; the
release workflow authenticates with the `HOMEBREW_TAP_DEPLOY_KEY` secret, a
write-scoped deploy key for the tap repository.

## License

[MIT](LICENSE)

```text
░██     ░██                          ░██    ░██
░██     ░██                          ░██
░██     ░██  ░███████   ░███████  ░████████ ░██░██    ░██
░██     ░██ ░██        ░██    ░██    ░██    ░██ ░██  ░██
░██     ░██  ░███████  ░█████████    ░██    ░██  ░█████
 ░██   ░██         ░██ ░██           ░██    ░██ ░██  ░██
  ░██████    ░███████   ░███████      ░████ ░██░██    ░██
```

## Correcting customer interactions

Correct or remove manually recorded interactions:

```sh
usetix customers contacts update 17 91 --note "Corrected call summary"
usetix customers contacts update 17 91 --kind phone_call_received --occurred-at 2026-09-08T12:00:00Z
usetix customers contacts delete 17 91 --yes
```

Updates preserve omitted fields. Automatically recorded announcement deliveries
are read-only (`editable: false`). `updated_at` records the last change.

Co-organizers supply `--event SLUG --order ORDER_CODE` on update and delete commands.

## Team and external co-organizers

```sh
usetix events invite-co-organizer friday-night promoter@example.com
usetix team list
usetix team invite promoter@example.com --event friday-night --event saturday-night
usetix team access 42 --event saturday-night
usetix team access 42 --clear-events --yes
usetix team deactivate 42 --yes
usetix team reactivate 42
usetix team invitations resend 81
usetix team invitations revoke 81 --yes
usetix events duplicate friday-night
```

`team access` replaces the complete event assignment. Roles are `scanner`, `manager`, `co_organizer`, or `promoter`. Team commands require venue access; external co-organizers create personal tokens under API Tokens in their dashboard sidebar and use the existing `usetix auth login`. Event commands and direct API requests then follow their current event assignments. Personal tokens cannot access the account-wide team, customer directory, refunds, shop/payment settings, or scanner.

The event JSON includes `media` with gallery IDs and order. Use `usetix api PUT /api/v1/accounts/{account_id}/events/EVENT_ID --data @event.json` for gallery, artwork, video and document changes.

### Promoters and promo codes

```sh
usetix team invite lisa@example.com --role promoter
usetix team list
# After Lisa accepts, use her membership ID:
usetix promo-codes create --code LISA --promoter 42 --event summer-night
usetix promo-codes list
usetix promo-codes show 17
usetix promo-codes update 17 --discount-amount 10
usetix promoters list --event summer-night --period month
usetix promoters list --json
usetix promo-codes deactivate 17 --yes
usetix promo-codes reactivate 17 --yes
```

New codes default to 0%: sales are attributed without changing the ticket price.
Omit `--event` for a shop-wide code. Updates preserve omitted fields; use
`--promoter 0` or `--event ''` to clear an unused assignment. Once a code has a
reservation or sale, the server locks its event and promoter assignment.
`--expires-at ''`, `--usage-limit 0`, and `--max-per-customer 0` clear those limits.

Promoter reports support `today`, `week`, `month`, `year`, and `all` (default),
based on purchase time in the account timezone. Revenue reflects completed
refunds and follows the event report; no commissions or payouts are calculated.
Owners/managers manage promoters and assignments through their existing tokens.
Promoters themselves use their read-only web dashboard and receive no API/CLI
or MCP access. Invite promoters without `--event`; events belong on their codes.

## Admission and arrivals

Read event check-ins from the local admission day onwards, including historical reports:

```sh
usetix events arrivals club-night
usetix events arrivals club-night --intervals
usetix events arrivals club-night --json
usetix events arrivals club-night --count
```

The summary includes redemption rate, recorded check-ins, outstanding admissions and the busiest interval. `--intervals` adds chronological buckets to human-readable output in the venue timezone, with UTC offsets. `--json` always includes all intervals in the normal `data` envelope; `--count` prints recorded check-ins. Each invocation reads once. Read tokens work, including personal co-organizer tokens for currently assigned events. Group members and guest-list admissions are counted individually. This is check-in history, not current occupancy or an attendance forecast.

See the [event arrivals API reference](https://usetix.io/docs/api/event-arrivals/).

### Lounge bookings

```sh
usetix events lounges list club-night
usetix events lounges bookings club-night --json
usetix events lounges accept club-night BOOKING_ID   # previews the fee; no write
usetix events lounges accept club-night BOOKING_ID --yes
usetix events lounges configure club-night --enabled --booking-mode instant --yes
usetix events lounges cancel club-night BOOKING_ID --yes
```

Confirmation immediately deducts the account's lounge fee plus VAT from Usetix Credit.
The default is EUR 8 before VAT for euro accounts; account pricing may differ.
Cancellations and no-shows never refund the fee. Minimum spend is paid at the venue; admission is separate.
`--json` includes the current `booking_fee` and original booking `credit_fee`.

### Ticket upgrades

Offer an event's dearer ticket to buyers of a cheaper one at checkout, for
example "+4 € Fastlane". Take ticket IDs from the suggestions `list` prints or
from `usetix api GET /api/v1/accounts/{account_id}/events/EVENT_ID/tickets`.

```sh
usetix ticket-upgrades status
usetix ticket-upgrades activate         # shows the fee; no change
usetix ticket-upgrades activate --yes
usetix events upgrades list summer-festival
usetix events upgrades offer summer-festival --from 11 --to 12 --benefit "No queue at the door"
usetix events upgrades update summer-festival 7 --layout compare
usetix events upgrades update summer-festival 7 --benefit ""   # remove the benefit line
usetix events upgrades pause summer-festival 7
usetix events upgrades resume summer-festival 7
usetix events upgrades remove summer-festival 7 --yes
usetix ticket-upgrades deactivate --yes
```

Upgrades are off until an owner or manager activates them for the account.
Activation agrees to Usetix's fee per switched ticket (EUR 0.30 plus VAT on the
standard per-ticket plan), paid from Usetix Credit; buyers never pay it, they
only pay the difference. Usetix Credit must be active to activate, and the
checkout offers upgrades only while it covers the fee. `list` shows each
upgrade's state (live, paused, or why it is off for now) and its results;
`--json` returns the API response unchanged. Layouts are `card` (default),
`compact`, `spotlight` and `compare`. Pausing keeps an upgrade and its results;
removing deletes both. See the
[ticket upgrades API reference](https://www.usetix.io/docs/api/ticket-upgrades/).

### Seat map and holds

A seated event's seat map says which places are free, in someone's checkout,
held, blocked or sold. A hold keeps places back from the shop under a name:
with `--email` a reservation the person buys through their own buy link, with
`--sales-point` that sales point's allotment, with only `--name` a block the
house keeps.

```sh
usetix events occupancy spring-showcase
usetix events occupancy spring-showcase --state free            # lists the free places and tables
usetix events occupancy spring-showcase --state free --ids-only # free place IDs, one per line
usetix events holds list spring-showcase
usetix events holds list spring-showcase --status all --json
usetix events holds create spring-showcase --place 5501,5502 --name "Erika Muster" \
  --email erika@example.com --expires-at 2026-11-14T17:00:00Z --send-link
usetix events holds create spring-showcase --standing-area 90 --quantity 10 --sales-point SALES_POINT_ID
usetix events holds create spring-showcase --place 5503 --name Technik
usetix events holds show spring-showcase 41
usetix events holds update spring-showcase 41 --expires-at ""   # no end
usetix events holds add-places spring-showcase 41 --place 5504
usetix events holds remove-places spring-showcase 41 --place 5502 --yes
usetix events holds send-link spring-showcase 41                # shows the recipient; sends nothing
usetix events holds send-link spring-showcase 41 --yes
usetix events holds release spring-showcase 41 --yes
usetix events holds release-places spring-showcase --place 5501 --yes
usetix events holds sell-places spring-showcase --seat 9010,9020 --category 3 --yes
```

`--place`, `--table` and `--standing-area` take the IDs `occupancy --state`
prints (`places[].id`, `tables[].id` and `standing[].id` in its JSON); repeat
them or separate IDs with commas. `--quantity` is the number of places in each
standing area. Places that are sold or in someone's checkout are left out of a
hold; places the house keeps move over to it; places reserved for someone else
stay theirs. A held place is never on sale in the shop. A hold ends when
everything is bought, when you release it or at its `--expires-at`, and its
places then go back on sale; removing a hold's last places releases it.

`holds list` shows the open holds; `--status fulfilled`, `released` or
`expired` lists the ones that ended that way and `--status all` every hold.
`show` reads any hold with its buy link (share it only with the person). An
`--expires-at` that doesn't read as a time or an unknown `--sales-point` is
refused with that field named. `occupancy --json` returns the complete seat
map unchanged; `--ids-only` and `--count` describe its numbered places,
filtered by `--state`. An event without a seat map has no occupancy (`404`).
Personal
co-organizer tokens work with holds of their assigned events; allotments are
the venue's. See the
[seat map and holds API reference](https://www.usetix.io/docs/api/holds/).

### Booking tickets

Book tickets for someone straight away, without the shop's checkout: free, or
as paid outside Usetix.

```sh
usetix events book club-night --ticket 12=2 --payment till --reference K-0042   # says what happens; books nothing
usetix events book club-night --ticket 12=2 --payment till --reference K-0042 --yes
usetix events book spring-showcase --place 5501,5502 --category 3=101 --payment bank_transfer \
  --reference RE-2026-17 --name "Lumivo GmbH" --email einkauf@lumivo.example --yes
usetix events book spring-showcase --place 5503 --category 3=104 --payment complimentary \
  --name "Erika Muster" --email erika@example.com --yes
usetix events book club-night --ticket 12=3 --payment complimentary --name "Lumivo Crew" --yes
usetix events book spring-showcase --standing-area 90 --standing-ticket 105 --quantity 4 --payment other --yes
```

`--payment complimentary` books a free guest-list party with no fee. It needs
`--name`, the name the door checks in, and takes one kind of selection:
numbered places, a standing area, or one `--ticket` on an event without a seat
map; whole tables are booked as paid only. The tickets go to `--email` when
given. `till` (your own till), `bank_transfer`,
`invoice` and `other` book an order with origin `box_office` at the tickets'
prices, with no fees passed on to the buyer. Usetix takes its usual fee for
these tickets from your Usetix Credit; without enough credit nothing is booked
and the error names the fee. `bank_transfer` and `invoice` need `--name` and
`--email`: the buyer gets an invoice from Usetix. Usetix records only where the
money was paid, never cash. Paid bookings need a venue token; personal
co-organizer tokens book free tickets only.

For an event without a seat map, pass quantities with `--ticket
TICKET_ID=QUANTITY` (IDs from `usetix api GET /api/v1/accounts/{account_id}/events/EVENT_ID/tickets`). For
a seated event, pass `--place` or `--table` IDs from `usetix events occupancy
SLUG --state free` with `--category CATEGORY_ID=TICKET_ID` for each price
category the occupancy lists; standing places take `--standing-area` with
`--standing-ticket` and `--quantity`. Places a hold keeps go straight from the
hold to the buyer and fulfil it once nothing is left. Your own bookings may use
any ticket that isn't archived, hidden and internal tickets included, and pass
its sale window; purchase limits don't apply.

`--json` returns the order as `orders show` does, with `outside_payment`
(`method`, `reference`) and `sales_point`. `orders refund` and `orders cancel`
work on box-office orders too: you pay the money back the way it came in, and
the refund is recorded as paid back outside Usetix and settles at once. See the
[orders API reference](https://www.usetix.io/docs/api/orders/#post-admineventsevent_slugbookings).

### Sales points

A sales point (Vorverkaufsstelle) sells your tickets at its own counter: its
people sell in the Usetix box office app and take the money in their own till.
Every sale is an order with origin `box_office` paid at the sales point; its
Usetix fee comes from your Usetix Credit.

```sh
usetix sales-points list
usetix sales-points create --name "Ticketshop Altstadt" --contact-name "Anna Weber" \
  --email info@altstadt.example --event spring-showcase --event club-night
usetix sales-points show SALES_POINT_ID
usetix sales-points update SALES_POINT_ID --all-events --sells-open-inventory=false
usetix sales-points invite SALES_POINT_ID counter@altstadt.example
usetix events holds create spring-showcase --place 5501,5502 --sales-point SALES_POINT_ID   # its allotment
usetix sales-points settle SALES_POINT_ID                  # shows the open period; records nothing
usetix sales-points settle SALES_POINT_ID --note "Transfer of 12 Nov" --yes
usetix sales-points settlements SALES_POINT_ID
usetix sales-points unsettle SALES_POINT_ID 7 --yes        # takes the latest settlement back
usetix sales-points export SALES_POINT_ID --output altstadt-sales.csv
usetix sales-points archive SALES_POINT_ID --yes
```

A sales point sells every event, or with `--event` only the events you name
(slugs; `update --event` replaces the list, `--all-events` sells every event
again). It sells its allotments and, unless `--sells-open-inventory=false`,
every free place. `list` and `show` give what it sold since its last
settlement (`open_since`, `open_sales`): sales, refunds, what it owes you and,
for information, the Usetix fees these sales took from your credit; `show`
also gives your team's note and when it was last settled. Commission is
between you and the sales point and not part of Usetix.

`settle` records what it sold up to now; the next period starts where the
settlement ends, and a later refund counts in the next one. Without `--yes`
it shows the open period's figures. `settlements` lists the latest 24,
newest first, with the figures each kept and its note; `unsettle` takes the
newest back. `invite` emails an invitation to sell at the sales point; people
who accept see only the box office app and appear in `team list` with their
sales point. Archiving ends their access, and archiving again changes nothing;
sales and settlements stay. `export` saves its sales as CSV with the same API
token, `--output -` writes to stdout, and nothing is saved when Usetix answers
with anything but CSV. Sales point commands need a venue token. See the
[sales points API reference](https://www.usetix.io/docs/api/sales-points/).

### Free pages and design versions

A free page is a whole page in your own design: a Liquid template and a
stylesheet in place of the shop's header, hero and blocks. Every command names
its page the same way: `home`, `events` (every event's page without one of its
own), a page of the website by its address, or `--event SLUG` for one event.

```sh
usetix free-pages show home
usetix free-pages set home --template home.liquid --stylesheet home.css --hold
usetix free-pages show home             # state, what visitors get, the check's findings
usetix free-pages publish home          # take the version that passed and waits live
usetix free-pages discard home --yes    # drop the version that waits
usetix free-pages set --event summer-festival --template summer.liquid
usetix free-pages check events
usetix free-pages remove about-us --yes

usetix free-pages blocks list home
usetix free-pages blocks hide home 77b0c2d4e6f8
usetix free-pages blocks unhide home 77b0c2d4e6f8
usetix free-pages blocks reword home 3f9a1c0b7d2e --text a81c4e02f6b9="Termine"
usetix free-pages blocks move home 77b0c2d4e6f8 --position 1

usetix free-pages design home --prompt "Dark and classy, the next dates on top"        # shows the price; no change
usetix free-pages design home --prompt "Dark and classy, the next dates on top" --yes
```

Usetix checks every version in a real browser, usually within a minute;
visitors keep the page they had until the new version passed. `set` sends only
the files you pass. With `--hold` the page waits once it passed until you
`publish` it; without it, it shows as soon as it passed. A change to a block is
the page's next version and is checked the same way. `show --json` returns the
API response unchanged, template and stylesheet included.

`design` has Usetix's AI write the whole page and hold it back for you. The
shop's first page is free; each further page costs Usetix's fee (3.00 in the
shop's currency plus VAT) from Usetix Credit, taken once the page passed its
check, and a page that doesn't pass costs nothing. Without `--yes` the command
reads the page, shows what this design costs (`design_fee`) and asks nothing;
with `--yes` it asks and prints the fee that was agreed (`design.fee`). `show`
names the price of the next design too. Personal co-organizer tokens work on
their assigned events' free pages but can't ask for a design.

Pictures, videos and fonts go through `usetix api` as signed direct-upload IDs
(`{"files": ["SIGNED_ID"]}`, `{"remove_files": ["poster.jpg"]}`). See the
[free pages API reference](https://www.usetix.io/docs/api/free-pages/).

A shop keeps several versions of its design, one live: the look plus its own
designs for the home page and for all events' pages.

```sh
usetix design-versions list
usetix design-versions create --name "Winter"            # a copy of the live version
usetix design-versions create --name "Winter, darker" --from 4
usetix design-versions rename 4 "Winter 2027"
usetix free-pages set home --version 4 --template winter.liquid
usetix free-pages show home --version 4
usetix design-versions publish 4        # shows what goes live; no change
usetix design-versions publish 4 --yes
usetix design-versions delete 4 --yes
```

`--version ID` works on a version's own `home` or `events` design with `show`,
`set`, `check`, `remove` and `blocks`; it reads `ready` once it passed and goes
live with its version. `publish --yes` changes the live shop at once: it wears
the version's look and shows its designs, and the version that was live is kept
to go back to. The live version can't be deleted. A version's look is changed
with `usetix api PUT /api/v1/accounts/{account_id}/website/versions/VERSION_ID/look`.

Themes are Usetix's ready-made designs for a whole shop: a look, the designs for
the home page and for all events' pages, and with some a few pages of the
website.

```sh
usetix themes list
usetix themes list --category theater
usetix themes show limelight
usetix design-versions create --theme limelight --name "Spring programme"
usetix free-pages blocks list home --version 7
usetix design-versions publish 7 --yes
```

`create --theme KEY` sets a theme up as a version that isn't live. From then on
it is yours: a copy that never changes with the theme. `design-versions list`
and `show` name the theme a version started as and say when the theme has a
newer release; `create --theme` again adds that release as another version, and
the one you have stays as it is. The pages a theme brings along are made as
drafts and open once its version is live.

### Waitlist

Collect double-opt-in subscribers when an event is sold out or before sales
start, and notify waiting subscribers when places open (billed from Usetix
Credit at newsletter rates):

```sh
usetix events update spring-showcase --waitlist-enabled --waitlist-automatic=false
usetix events waitlist show spring-showcase
usetix events waitlist entries spring-showcase --filter waiting --all
usetix events waitlist remove spring-showcase 418 --yes
usetix events waitlist notify spring-showcase                     # previews cost; sends nothing
usetix events waitlist notify spring-showcase --recipients 10 --yes
```

`notify` without `--yes` previews how many subscribers would be notified, the
Usetix Credit cost, available credit, and any blocker without sending. With
`--yes` it previews and sends using the fresh `preview_id` (or accepts
`--preview-id` with `--recipients` for atomic scripted sends). See the
[waitlist API reference](https://www.usetix.io/docs/api/waitlist/).

### Webhooks

Manage outbound webhooks, inspect trigger samples, view delivery history, and
redeliver failed attempts:

```sh
usetix webhooks list
usetix webhooks create --name "CRM updates" --url https://example.com/usetix \
  --action order.paid --action ticket.redeemed
usetix webhooks show 42
usetix webhooks update 42 --action order.paid,order.refunded
usetix webhooks update 42 --pause
usetix webhooks activate 42
usetix webhooks events --action order.paid --event spring-showcase --json
usetix webhooks deliveries 42
usetix webhooks redeliver 42 901 --yes
usetix webhooks delete 42 --yes
```

Account tokens manage account webhooks; personal co-organizer tokens manage
their own membership's webhooks scoped to assigned events. `show` and `create`
include `signing_secret` — keep it secret. See the
[webhooks API reference](https://www.usetix.io/docs/api/webhooks/).
