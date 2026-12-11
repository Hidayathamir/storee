# Storee Feature Board

> **How to use:** start opencode from the project root
> (`cd /home/hidayat/data-d/myrepo/storee && opencode`), then say
> **"go implement the next feature."**
> The session reads this file, implements the first unchecked feature,
> updates this file, and stops. One feature per session.
> Starting outside the project root breaks the flow: AGENTS.md will
> not auto-load and this board is not at a known path.

---

## State

- Last completed: **F13 — Notification**
- Next feature: **none — board complete**
- MVP scope: F0–F7 complete. F8+ is backlog.
- Assumptions made this session (F13):
  - Notifications are in-app rows (table `notifications`, unique
    user+order+type) delivered via the outbox: payment confirm
    (→paid), shipment create (→shipped, with tracking number) and
    shipment complete (→completed) insert an `order.status` outbox
    event in the same transaction as the status flip; reconcile/heal
    paths re-emit and the consumer dedups, so a lost first emit
    self-heals. Kafka-disabled drops the event (email-producer parity).
  - Consumer is idempotency-wrapped per group, validates the event
    (invalid = non-retryable → DLQ), and inserts idempotently; reads
    are buyer APIs: `GET /api/notifications` (cursor, newest first),
    `GET /api/notifications/unread-count`,
    `PUT /api/notifications/:id/read` (repeat = no-op, foreign = 404),
    `PUT /api/notifications/read-all`.
- Assumptions made this session (F12):
  - Wishlist is per-user product saves: POST/DELETE
    /api/products/:id/wishlist, GET /api/wishlist (own only), and
    GET /api/products/:id/wishlist/status. Add/remove are idempotent
    (ON CONFLICT DO NOTHING + reload; repeat remove is 200 "ok"). Add
    and status require the product to exist (404 unknown); drafts may
    be wishlisted. List is cursor-paginated newest first; products
    hydrate live by ID in wishlist order (missing product is null).
  - Follow seller is user-to-user (single-seller MVP: the target user
    id is the seller): POST/DELETE /api/users/:id/follow (idempotent),
    GET /api/users/:id/followers and /following (public, cursor-
    paginated, hydrated public users without email), and
    GET /api/users/:id/follow/status (auth). Self-follow is 400;
    unknown seller is 404 on follow/status/lists.
  - Tables wishlist_items and seller_follows are hard deletes with a
    unique pair and FK cascade; seller_follows also checks
    follower <> following. Two usecases (wishlistusecase,
    sellerfollowusecase) mirror the review slice shape.
- Assumptions made this session (F11):
  - Search is `GET /api/products/_search?q&category_id&limit&offset`
    (public, optional auth like product reads); results hydrate from the
    database by ID in relevance order (live price/images/rating), so the
    index stores only id/name/slug/description/category/status/images.
  - Guests see active only (ES status filter + DB re-check); signed-in
    seller also sees drafts, matching product list/detail semantics.
  - Total is ES count adjusted for hydration filtering. Indexing is
    best-effort post-commit on create/update/delete/image upload
    (refresh=true); a search outage never fails the product write.
  - `POST /api/products/_reindex` (authenticated) backfills products
    created before search shipped; index `products` is created lazily.
- Assumptions made this session (F10):
  - Vouchers: code unique among active rows (soft-deleted codes reusable),
    types amount/percent (percent <= 100), min_spend, optional usage_limit
    (0 = unlimited), expiry. Codes are case-sensitive. Update is blocked
    once redeemed; delete is soft. Writes are authenticated (seller MVP).
  - Checkout takes an optional voucher_code: subtotal is computed from
    flash-split item prices, then the discount (amount capped at subtotal;
    percent truncates) is redeemed in the same transaction as stock/cart
    clearing. Order stores subtotal, voucher_id/code snapshot and
    discount_amount; total = subtotal - discount. Invalid voucher (unknown
    404, expired/below-min-spend 400, exhausted 409) fails the whole checkout.
  - Flash sales are time-boxed windows with per-variant flash_price (<
    regular price) and flash_stock (<= variant stock) pools. A buyer gets
    promo units first up to remaining pool, remainder at regular price;
    physical stock decrements by full quantity. Promo counters are consumed
    transactionally with a row lock (a lost race fails checkout 409 rather
    than silently repricing). Overlapping active sales: earliest ends_at
    wins. Order items snapshot flash price + regular/flash quantities.
  - Cart reads show live promo price/availability and split-priced
    subtotals; POST /cart/preview computes subtotal/discount/total without
    reserving stock (stock, expiry and min-spend still validated).
  - Product detail carries preloaded variants with live flash fields;
    variant list/create/update attach the active promo too.
- Assumptions made this session (F9):
  - Reviews live in product_reviews, one per buyer per product (unique
    product_id+user_id); second create is 409. Create requires a
    completed order containing the product (else 403); unknown product
    is 404. Rating is 1-5 (validated); text is optional, max 2000.
  - Update/delete are owner-only (foreign review is 404); delete is a
    hard delete returning "ok" like other deletes.
  - Reads are public via optional auth so drafts stay hidden from
    guests (404) but visible to the signed-in seller, matching
    product reads. List is cursor-paginated newest first.
  - Product detail/list carry average_rating + review_count from one
    grouped AVG/COUNT query per request (rounded to 2dp; zero when no
    reviews). GET /products/:id/reviews/summary exposes the same stats.
- Assumptions made this session (F8):
  - Shipments are one row per order (unique order_id) with
    courier/service/tracking_number; creating one requires a paid
    order, flips it to shipped, and stamps shipped_at in the same
    transaction. Any authenticated user may ship (single-seller
    MVP, same pattern as writes); replay on shipped/delivered is
    409, unknown order is 404.
  - Buyer confirms receipt via POST /orders/:id/complete: flips
    shipment to delivered and order to completed in one
    transaction; replay is a no-op 200, non-owner is 404. A lost
    delivery race returns 409 instead of a false success, and a
    delivered-on-shipped divergence heals the order on retry.
  - Order status check now also allows shipped/completed
    (migration); GET /orders/:id/shipment is owner-only.
- Assumptions made this session (F7):
  - Payment is one row per order (unique order_id). Pay on a
    pending_payment order reuses the existing pending payment;
    non-pending orders get 409, non-owner/unknown gets 404.
  - Confirm is an unauthenticated, guest-rate-limited callback
    gated by the payment token (required only while pending);
    it dedups through message_idempotency inside the confirm
    transaction and never echoes the token back.
  - Confirming a cancelled order marks the payment failed and
    leaves the order cancelled (200, no error, no retry loop);
    replaying any confirm is a no-op 200.
- Assumptions made this session (F6):
  - Order items snapshot product name, SKU, unit price, quantity,
    and options into order_items/order_item_options from the locked
    variant + product rows; later edits never change past orders.
    FKs to address/variant/product use RESTRICT so hard deletes
    cannot erase order history (soft deletes unaffected).
  - Checkout locks cart, then each variant, then its product, in
    one transaction; any unavailable item (soft-deleted variant or
    product) or stock shortage fails 409 with nothing written.
    Empty cart (no row or no items) is 400.
  - Cart clears by deleting the snapshotted rows with a quantity
    re-check, so a racing quantity edit aborts checkout (409)
    instead of being silently lost; stock decrements via the
    guarded variant repository update in the same transaction.
  - address_id must belong to the buyer (else 404); only the id is
    stored on the order. Orders list is cursor-paginated (newest
    first), own orders only; foreign order reads are 404.
- Assumptions made this session (F5):
  - Carts are per user with no guest cart; the cart row is created
    on first add (unique user_id, ON CONFLICT DO NOTHING + reload).
  - Adding the same variant merges quantity via an atomic upsert
    on the active (cart_id, variant_id) partial unique index;
    quantity defaults to 1 when omitted.
  - Stock is checked against the locked live variant on add and
    update (create, merge, and post-upsert reload); exceeding
    stock is 409. Reads join live variant/product (name, price,
    stock, first image, options); total is server-computed.
  - Items whose variant was soft-deleted are excluded from the
    cart response and total (F6 must still reject them at
    checkout). Empty cart (no row yet) returns user_id with
    empty items and total 0.
  - Quantity is set-only on update (min 1); removal is a soft
    delete, so re-adding a variant creates a fresh row.
- Assumptions made this session (F4):
  - Variants live in product_variants + product_variant_options
    (one row per option name/value); PUT replaces options.
  - SKU unique across all products via a partial unique index
    (deleted SKUs reusable); duplicate option names rejected (400).
  - Price/stock are int64 minor units, >= 0 (DB check + validation).
    Product price is derived min variant price (null when no variants),
    attached on list via one grouped query and on detail via preload.
  - Stock decrement is a usecase method with a guarded conditional
    UPDATE (stock >= qty, else 409 conflict); no HTTP endpoint —
    F6 checkout calls it.
  - Product delete soft-deletes variants in the same transaction;
    variant rows stay soft-deleted, options cascade on hard delete.
  - Variant writes are authenticated (seller); variant list requires
    auth too (board places it with the writes; single-seller MVP).
- Assumptions made earlier (F3):
  - MVP is single-seller, so drafts are visible to any authenticated
    user (the seller); guests see active only. Authenticated writes.
  - Public reads use optional auth (bad/absent token = guest) so the
    seller sees drafts on the same endpoints; invalid token never 401s.
  - Pagination is cursor-based via pkg/pagination (has_more/next_cursor).
  - Images up to 5: JSON create/update takes stored URLs (http/https);
    upload via POST /products/:id/images (multipart, sniffed, ≤10MB,
    unique key products/<id>/... via s3key). Omitted images on PUT keep
    the gallery; explicit list replaces it.
  - Product delete is soft; product_images cascade on hard delete.
- Assumptions made earlier (F2):
  - Endpoints live under `/api/categories` with AuthMiddleware, like
    `/api/addresses`; the catalog is single-seller, no public read yet.
  - The products table arrives with F3, so `CountProducts` probes for
    its existence and counts zero until then; the guard is in place so
    F3 only needs the table.
  - PUT omitting parent_id moves the category to root; explicit null
    is the same. Moving a category under its own descendant is rejected.
  - Delete is a soft delete; the partial unique index on slug applies
    only to active rows, so a deleted slug can be reused.
  - Tree builder accepts any depth and guards against parent cycles
    with a visited set; orphans (missing parent) are promoted to roots.
- Assumptions made earlier (F1):
  - Endpoints live under `/api` like every other route (`/api/addresses`);
    the board text omits the prefix.
  - Create/update with `is_default: true` clears the previous default
    in the same transaction; `is_default: false` on update unsets.
  - Delete is a hard delete; deleting the default leaves no default
    (no promotion), per criteria.
  - List is ordered default-first, then newest first.
  - Seed is idempotent via NOT EXISTS guards; the partial unique
    index backstops one-default races.
- Assumptions made earlier (F0):
  - users keeps its avatar_url and bio columns: they are base-table
    columns, not demo tables, and the user e2e tests cover them.
  - The search outbound went with the demo (image search); F11
    reintroduces product search on the kept Elasticsearch infra.
  - Storage identifiers were renamed image to file (UploadFile,
    PresignUpload, bucketname.File, s3key.File) so internal/ is grep
    clean; the bucket value stays "image" per AGENTS.md.
  - The storages wiring stays in SetupUsecases although it has no
    consumer yet; F3 (product images) will use it.
  - Migration history was rewritten (demo migrations deleted) rather
    than appending drop migrations; a fresh DB gets only the base
    tables, which is what the criterion asks for.
  - The pre-commit smoke test now exercises user flows only
    (test/manual/user_smoke.http); the demo smoke file was deleted.

---

## Session protocol (for the agent)

1. Read this file fully.
2. Pick the **first unchecked feature** under "Features".
   If all are checked: report "board complete" and stop.
3. Create a branch `feat/<id>-<slug>` from `main`.
4. **Pre-flight before writing code:**
   - Read `AGENTS.md` — the Rules section is the contract.
   - Read the architecture doc (`docs/`, the `architecture` skill).
   - Open one pattern slice end to end: `internal/usecase/userusecase/`
     + `internal/inbound/http/user_controller.go` + its repository and
     migration. Copy that shape; do not invent a new one.
5. Implement the feature. Follow `AGENTS.md` (layer rules, decorator
   `*_mw_logger.go` wrappers, Conventional Commits).
   Pattern source: `internal/usecase/userusecase/` and
   `internal/inbound/http/user_controller.go`.
6. **Template fidelity check before merging:** run `make check-rules`
   and `make check-codegen` locally — both must be clean. (Hooks also
   run them at commit/push; running early surfaces drift sooner.)
7. Done means: every acceptance criterion passes, unit tests green,
   `make build` green, `make generate` + `make swag` run if any
   interface changed, and the feature's e2e test passes
   (`make e2e-full`, or infra up + `make run-all` + `make go-e2e-test`).
8. Review the diff against the criteria (fresh eyes: dispatch a
   reviewer subagent). Fix findings before merging.
9. Merge the branch into `main`, push `main`.
10. Update this file **in the same push**: check the feature box,
   update "State" (last completed + next feature).
11. Stop. Do not start the next feature in the same session.

## Session rules (behavior, not steps)

- **Do not ask the user anything.** When the feature is ambiguous,
  assume the most reasonable answer, record it under "State" as
  "assumption made: <one line>", and mention it in the final report.
  The user reviews the merged result, not the questions.
- **Stay inside the project directory.** Read and write only inside
  this repo — paths outside trigger a permission prompt that breaks
  the unattended flow.
- **Never merge with open findings.** If a reviewer finding cannot be
  fixed, record it under "State" instead of asking.

## Assumptions (already decided — do not re-ask)

- MVP is single-seller (no seller/vendor domain).
- Order statuses in MVP: `pending_payment`, `paid`, `cancelled`.
- Cleanup removes Instagram-demo support features (like, follow,
  hashtag, saved, notif, story views, image tags, comment likes).
- Payment is a mock gateway (no real provider integration yet).
- Cart is per-user, no guest cart, no merge.

---

## Features

### Phase 0 — Cleanup

- [x] **F0 — Remove demo domain**
  - Delete stories, images, comments, chat, reposts and their support
    features (hashtag, saved, notif, story views, image tags,
    comment likes, like, follow) from every layer: entity, migration,
    repository, usecase, dto, converter, controller, route, consumer,
    producer, seed, tests.
  - Keep: user/auth, idempotency, outbox, and shared infra
    (config, cache, search, storage, email, messaging, telemetry).
  - After `make migrate` on a fresh DB, only base tables remain
    (users + infrastructure tables). Choose the mechanism
    (drop migrations or rewritten history) — result matters, not method.
  - Criteria:
    - `go build ./...` and unit tests pass.
    - `make generate` + `make swag` produce no demo references.
    - No file under `internal/` mentions story/image/comment/chat/repost
      (grep clean).
    - Swagger documents only remaining endpoints.
    - Demo e2e tests deleted; `test/e2etest/` keeps only the user and
      email-verification e2e tests, and they still pass.

### Phase 1 — User

- [x] **F1 — Address book**
  - User can create, list, update, delete shipping addresses.
  - Fields: recipient name, phone, label (home/office/other),
    province, city, district, postal code, detail address,
    `is_default` (one default per user).
  - Endpoints: `POST /addresses`, `GET /addresses`,
    `PUT /addresses/:id`, `DELETE /addresses/:id`,
    `PUT /addresses/:id/default`.
  - Criteria:
    - Migration + entity + repository (+mw_logger) + usecase
      (+mw_logger) + controller, following the userusecase pattern.
    - Setting a default unsets the previous default (transactional).
    - Delete of the default address is allowed; default becomes none.
    - Unit tests for usecase; handler test for routes.
    - Seed: one demo user with two addresses.
    - E2e: create address → appears in list → set default flips the
      previous default.

### Phase 2 — Catalog

- [x] **F2 — Category**
  - Category CRUD with one level of hierarchy (parent category).
  - Fields: name, slug (unique), parent_id (nullable).
  - Endpoints: `POST /categories`, `GET /categories` (tree),
    `PUT /categories/:id`, `DELETE /categories/:id`.
  - Criteria:
    - Full slice (entity → repository → usecase → controller) + tests.
    - Delete blocked when the category has children or products
      (error response, not silent cascade).
    - Tree endpoint returns parents with nested children.
    - E2e: create parent + child category → tree shows nesting →
      delete parent blocked while child exists.

- [x] **F3 — Product**
  - Product CRUD belonging to a category.
  - Fields: name, slug (unique), description, category_id,
    status (`draft`, `active`), images (up to 5, stored via the
    storage outbound).
  - Endpoints: `POST /products`, `GET /products` (paginated, filter
    by category and status), `GET /products/:id`,
    `PUT /products/:id`, `DELETE /products/:id` (soft delete).
  - Criteria:
    - Full slice + tests. Pagination follows `pkg/pagination`.
    - Only `active` products appear in the public list; `draft`
      visible to owner only.
    - Image upload uses the existing storage outbound (minio).
    - E2e: create draft product → absent from public list → activate
      → upload image → present in list.

- [x] **F4 — Product variant**
  - Variants per product: option combinations (e.g. color=red,
    size=M) with own price, stock, and SKU (unique).
  - Endpoints: `POST /products/:id/variants`,
    `GET /products/:id/variants`,
    `PUT /variants/:id`, `DELETE /variants/:id`.
  - Criteria:
    - Full slice + tests. SKU unique across products.
    - Product price = min variant price (derived, for display).
    - Stock decrement is guarded (no negative stock) — enforced in
      the usecase, covered by test.
    - Deleting a product soft-deletes its variants.
    - E2e: create two variants with different prices → product price
      equals the min variant price.

### Phase 3 — Cart

- [x] **F5 — Cart**
  - Per-user cart: add variant, change quantity, remove item, list.
  - Endpoints: `POST /cart/items`, `GET /cart`,
    `PUT /cart/items/:id`, `DELETE /cart/items/:id`.
  - Criteria:
    - Full slice + tests. One cart per user (created on first add).
    - Adding the same variant twice increases quantity.
    - Cart item stores variant_id; reads join live product/variant
      data (name, price, stock, image).
    - Cart total = sum of item price × quantity (server-computed).
    - Adding out-of-stock variant returns an error.
    - E2e: add variant to cart → add same variant again (quantity
      merges) → update quantity → total correct → remove item.

### Phase 4 — Checkout

- [x] **F6 — Order**
  - Create an order from the cart; order items snapshot product
    name, variant options, and unit price at checkout time.
  - Endpoints: `POST /orders` (from cart, with address_id),
    `GET /orders` (own orders, paginated), `GET /orders/:id`.
  - Criteria:
    - Full slice + tests. Order created in `pending_payment`.
    - Cart is cleared (or the created items removed) on success.
    - Total = sum of item snapshots; stored on the order.
    - Stock is decremented at order creation (guarded).
    - Order item keeps a snapshot — later product edits do not
      change a past order. Covered by test.
    - E2e: full checkout — cart with two items → create order →
      cart empty → stock decremented → editing the product later
      does not change the order snapshot.

### Phase 5 — Payment

- [x] **F7 — Payment (mock gateway)**
  - Pay a pending order through a mock gateway; confirmation flips
    the order to `paid`.
  - Endpoints: `POST /orders/:id/pay` (creates payment, returns
    mock payment url/token), `POST /payments/:id/confirm`
    (simulates gateway callback).
  - Criteria:
    - Payment entity + slice + tests. Status: `pending`, `paid`,
      `failed`.
    - Confirm is idempotent (second confirm does not double-pay) —
      use the idempotency infrastructure.
    - Only `pending_payment` orders can be paid; otherwise error.
    - Order becomes `paid` after successful confirm; payment and
      order update in one transaction.
    - Cancelled order + pending payment: confirming a cancelled
      order marks the payment `failed` and leaves the order.
    - E2e: pay order → confirm → order `paid` → confirm again
      (idempotent, still one payment).

### Phase 6 — Backlog (after MVP)

- [x] **F8 — Shipping** — courier selection, shipment record,
  tracking number; `paid → shipped → completed` (buyer confirms
  receipt).
- [x] **F9 — Review** — rating (1–5) + text review per product,
  only by buyers with a `completed` order; product average rating.
- [x] **F10 — Voucher & flash sale** — voucher (amount/percent,
  min spend, expiry) applied at checkout; flash sale = time-boxed
  variant price/stock.
- [x] **F11 — Search** — product search via Elasticsearch (the
  search outbound already exists in the template).
- [x] **F12 — Wishlist & follow seller** — like/wishlist and
  follow, re-introduced for e-commerce (product wishlist, seller
  follow).
- [x] **F13 — Notification** — order status notifications
  (paid, shipped, completed) via the messaging/outbox infra.

---

## Dependency order (do not skip)

F0 → F1 → F2 → F3 → F4 → F5 → F6 → F7 → F8…

Cart needs variants (F5 ← F4). Order needs cart (F6 ← F5).
Payment needs order (F7 ← F6).