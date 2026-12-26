# API coverage

The Usetix CLI speaks exclusively to the `/api/v1` REST API. It discovers the
token's account automatically once per invocation via `GET /api/v1/integrations/me`
and translates `/api/v1` cent amounts, basis points, and opaque IDs back into
the stable CLI `--json` contract so existing customer scripts keep working
unchanged after `brew upgrade usetix`.

There are two coverage levels:

- **Typed** — a discoverable Cobra command with domain-aware flags and styled
  output.
- **Direct** — complete request/response access through
  `usetix api METHOD PATH` against `/api/v1/...`, with automatic `{account_id}`
  substitution, JSON from `--data`, `@file`, or stdin, and raw downloads via
  `--output` for CSV, XLSX, and PDF exports. Passing legacy `/admin/...` paths
  fails locally and suggests the matching `/api/v1` route.

| Documented area | Typed command | Direct `/api/v1` access | Status |
|---|---|---|---|
| Authentication | `auth login`, `auth status`, `auth logout` | `GET /api/v1/integrations/me` | Typed local token validation and storage; account discovery automatic |
| Shared tasks | `tasks list/show/people/create/update/move/comments/comment/archive/restore/delete` | `api ... /api/v1/accounts/{account_id}/tasks...` | Typed for board filters, assignments, due dates, comments, ordering, versions, archive/restore, and deletion |
| Events | `events list/show/open-answers/create/update/archive/unarchive/delete/publish/unpublish/duplicate` | `api ... /api/v1/accounts/{account_id}/events...`, `.../event-directory` | Typed for event lifecycle (including archival, `--archived`, waitlist and 3D seat-view flags, hard-ticket admission stats, duplication), post-purchase attendee notes, and missing-answer follow-up |
| Admission and arrivals | `events arrivals SLUG` | `api GET /api/v1/accounts/{account_id}/events/{event_id}/arrivals` | Typed totals, redemption rate, peak and chronological intervals; read-only, including assigned events for co-organizers |
| Venues | — | `api ... /api/v1/accounts/{account_id}/venues...` | Direct |
| Performers | — | `api ... /api/v1/accounts/{account_id}/performers...` | Direct |
| Tickets | — | `api ... /api/v1/accounts/{account_id}/events/{event_id}/tickets...` | Direct (including ticket phases via `preceding_ticket_id`) |
| Ticket upgrades | `events upgrades list/offer/update/pause/resume/remove`, `ticket-upgrades status/activate/deactivate` | `api ... /api/v1/accounts/{account_id}/events/{event_id}/ticket-upgrades...`, `.../ticket-upgrades/activate` | Typed |
| Lounge reservations | `events lounges list/bookings/configure/accept/reject/cancel` | `api ... /api/v1/accounts/{account_id}/events/{event_id}/lounges...`, `.../lounge-settings`, `.../lounge-bookings...` | Typed for event lounge configuration and booking reviews; venue catalog CRUD is direct |
| Website and CMS | — | `api ... /api/v1/accounts/{account_id}/pages...`, `.../blog-posts...`, `.../redirects...` | Direct |
| Shop and event looks | — | `api ... /api/v1/accounts/{account_id}/look/v2`, `.../events/{event_id}/look/v2` | Direct |
| Free pages | `free-pages show/set/check/publish/discard/remove/design`, `free-pages blocks list/hide/unhide/reword/move` | `api ... /api/v1/accounts/{account_id}/website/free-pages...` | Typed (`GET`/`PUT`/`DELETE`, `/publish`, `/discard`, `/check`, `/blocks`, and `/website/designer/requests`) |
| Design versions | `design-versions list/show/create/rename/delete/publish`, `free-pages ... --version ID` | `api ... /api/v1/accounts/{account_id}/website/versions...` | Typed; changing a version's look uses `PUT .../versions/{version_id}/look` |
| Themes | `themes list/show` | `api GET /api/v1/shop-themes...` | Typed; a theme is set up with `design-versions create --theme KEY` |
| Event FAQs & checkout fields | — | `api ... /api/v1/accounts/{account_id}/events/{event_id}/faqs...`, `.../checkout-fields...` | Direct |
| Promo codes & promoters | `promo-codes list/show/create/update/deactivate/reactivate`, `promoters list` | `api ... /api/v1/accounts/{account_id}/promo-codes...`, `.../promoters/report` | Typed codes, discounts, limits, activation, promoter assignment, and promoter sales reporting |
| Promoter programs & guest lists | — | `api ... /api/v1/accounts/{account_id}/promoter-programs...`, `.../promoter-guests...` | Direct |
| Event communications | — | `api ... /api/v1/accounts/{account_id}/events/{event_id}/communications...` | Direct |
| Gift vouchers | `vouchers list/report/show/issue/adjust/block/unblock/retry-delivery/import`, `vouchers products list/show/create/update/archive/remove-image`, `vouchers on-site-redemption status/enable/disable` | `api ... /api/v1/accounts/{account_id}/vouchers...`, `.../vouchers/search`, `.../vouchers/lookup`, `.../voucher-templates...`, `.../voucher-imports...`, `.../settings/voucher-on-site` | Typed (`vouchers products remove-image` waits on Paket 1/3) |
| Guest-list signup links & review | `events guest-list forms/create/form/configure/rotate/requests/approve/reject` | `api ... /api/v1/accounts/{account_id}/events/{event_id}/guest-list-forms...`, `.../guest-requests...` | Typed (`configure` waits on Paket 10) |
| Waitlist | `events waitlist show/entries/remove/notify` | `api ... /api/v1/accounts/{account_id}/events/{event_id}/waitlist...` | Typed status, entries, removal, preview, and wave notification |
| Seat map and holds | `events occupancy`, `events holds list/show/create/update/add-places/remove-places/send-link/release/release-places/sell-places` | `api ... /api/v1/accounts/{account_id}/events/{event_id}/seatmap...`, `.../holds...` | Typed (`update`, `add-places`, `remove-places`, `send-link`, `release-places` wait on Paket 10) |
| Orders | `orders list/show/tickets/refund/cancel/resend-confirmation/archive/unarchive` | `api ... /api/v1/accounts/{account_id}/orders...`, `.../orders/search`, `.../orders/{id}/tickets.pdf` | Typed (`orders archive` / `unarchive` wait on Bereiche A & F) |
| Booking tickets (box office) | `events book` | `api POST /api/v1/accounts/{account_id}/box-office/orders`, `.../events/{event_id}/guest-parties` | Typed for free guest-list bookings and paid off-platform box-office orders |
| Customers | `customers list/show/update`, `customers contacts list/show/log/update/delete` | `api ... /api/v1/accounts/{account_id}/customers...`, `.../customers/search`, `.../contacts/search` | Typed directory, details, updates, and paginated contact history |
| Analytics and Live View | `analytics shares/share/revoke` | `api ... /api/v1/accounts/{account_id}/analytics...` | Typed expiring report links; detailed/live reports direct |
| Webhooks | `webhooks list/show/create/update/activate/delete/events/deliveries/redeliver` | `api ... /api/v1/accounts/{account_id}/webhooks...`, `/api/v1/integrations/sample/{action}` | Typed CRUD, pause/activate, samples, delivery history, and redelivery; raw signed delivery fetch via `usetix api` |
| Sales points | `sales-points list/show/create/update/archive/invite/settle/settlements/unsettle/export` | `api ... /api/v1/accounts/{account_id}/sales-points...`, `.../sales.csv` | Typed (including live open sales, settlement notes, and CSV export) |
| Team & invitations | `team list/invite/access/deactivate/reactivate`, `team invitations resend/revoke`, `events invite-co-organizer` | `api ... /api/v1/accounts/{account_id}/members...`, `.../invitations...` | Typed (`team invitations resend` waits on Paket 6) |
| CSV/XLSX/PDF exports | `orders tickets` | `api GET /api/v1/accounts/{account_id}/... --output FILE` | Direct via `--output` with Bearer auth |
| Scanner | — | `api ... /scanner/...` | Direct |
| Public storefront feed | — | `api GET /api/v1/shops/{slug}... --no-auth` | Direct |

## Translation notes (`/api/v1` → CLI contract)

- **Account discovery:** `GET /api/v1/integrations/me` runs once per CLI invocation and caches the primary account ID, slug, role, and token scope.
- **Money & percentages:** `/api/v1` integer cents and basis points are formatted back to CLI `{"amount": "42.00", "currency": "EUR"}` and decimal percentages (`"19.0"`).
- **Status codes:** `/api/v1` `400 Bad Request` validation responses normalize to `code: "validation"` (matching legacy Rails `422`), and read-only token `403 Forbidden` responses on write requests normalize to `code: "auth_required"` (matching legacy Rails `401`).
- **Retired `/admin/*` endpoints:** Older CLI versions calling `/admin/*.json` receive `410 Gone` from the server with upgrade instructions (`brew upgrade usetix`).
