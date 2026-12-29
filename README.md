# Storee

Architecture, conventions, and how to run the project: [AGENTS.md](AGENTS.md).

## Run

Needs Docker only. One host port:

```bash
APP_ENV=development make run-all   # local development
# open http://localhost:23001 (APP_PORT to change)
```

Compose defaults to production. Supply a random `AUTH_JWT_SECRET` of at least 32 bytes, shared by API replicas. Set `AUTH_ENFORCE_EMAIL_VERIFICATION=true` to require verification; production then also needs a real mail server (`EMAIL_SMTP_HOST`, `EMAIL_SMTP_PORT`, `EMAIL_SMTP_USERNAME`, `EMAIL_SMTP_PASSWORD`, `EMAIL_FROM`). Only explicit development mode enables the local signing fallback in Compose.

### Account names

Usernames are case-insensitive at registration and login. The migration stops if two active accounts have the same lowercase name. Rename one of them first, then run `make migrate` again.

To request a verification link, send `POST /api/users/_resend_verification` with `{"email":"user@example.org"}`. A valid request returns `202` for unknown, verified and unverified addresses. Unverified accounts can receive one email per minute. A resend preserves a valid link and its expiry. Expired links are replaced with a link valid for 24 hours. Keep the producer and email consumer running.

Use `APP_ENV=development DEV_INFRA=1 make run-all` to publish development services on loopback. Use the same flag with `make stop-all`. Live tests require `E2E_DISPOSABLE=1 make e2e-full` and use separate stores.

## Frontend / CORS

- The API allows `http://localhost:5173` and `http://127.0.0.1:5173` by default. Set `WEB_CORS_ALLOWED_ORIGINS` to your frontend origin, e.g. `WEB_CORS_ALLOWED_ORIGINS=https://app.example.com`.
- Send the token as `Authorization: Bearer <token>`. The API also accepts the httpOnly `access_token` cookie that login sets.
- The same allow-list guards the presigned image proxy (`/image/...`).
- Host-run note: without the image proxy, presigned uploads go straight to MinIO, whose bucket must allow the same origin/methods (`PUT`, `GET`) or the browser blocks them.
- A browser frontend on another port (e.g. Vite on `:5173`) can call `http://localhost:23001/api/...` directly. No proxy needed.

## Who can do what

| Action | Buyer | Seller | Admin |
| :--- | :--- | :--- | :--- |
| Change a product, variant or image | no | own | all |
| Create or change vouchers and flash sales | no | own shop only | platform and all shops |
| See and ship a paid order | no | own | all |
| Answer a return request | no | own | all |
| Decide a disputed return, list every order | no | no | yes |
| Read reported chat messages, resolve a report | no | no | yes, but not about their own chat |
| Ban a user, remove a ban | no | no | yes, but not another admin |
| Manage categories, rebuild the search index | no | no | yes |
| See draft products | no | own, with `seller_id` in the list and search | all, with `seller_id` in the list and search |

- A shop voucher discounts only the items of that shop. A platform voucher discounts the whole cart.
- A checkout makes one order per shop. One payment covers all of them, so they are paid, cancelled or expired together. Each seller then ships only their own order.
- A seller cannot buy their own products.
- The buyer pays shipping for each shop: price per kilogram (rounded up) by courier and by the zone of the buyer's province. The prices in `internal/entity/shipping_entity.go` are examples, not real courier prices. An unknown province gets the highest price.
- Chat (`/api/chats`): a user can write to a shop that has an active product. A shop can write only to a user who wrote to it or ordered from it. Two users with a chat or an order can always write to each other. Only the two users see the messages, except after a report. A message can show one active product of the two users. A photo (JPEG, PNG, WebP or GIF, up to 10 MB) is its own message; the private bucket `chat-photo` keeps it, and the API shows it only to the two users, and to an admin after a report. The web page asks for new messages every few seconds.
- Block: a user can block a chat partner. Then neither of them can send messages to the other. Old messages stay, and orders still work.
- Report: a user can report a partner who wrote to them (spam, fraud, abuse or other). An admin then sees the last 50 messages before the report, with their photos, but no later ones. Each user can have one open report about the same partner. To resolve a report only closes it; it does not ban the user.
- Ban: an admin gives a reason. The user is signed out at once, and the login shows the reason. The products of the shop are hidden, and nobody can buy them. `workerorderexpiry` cancels and refunds the paid orders of the shop that are not shipped, also an order that is paid after the ban. Shipped orders continue, and an admin decides the returns. The purchases of the banned user at other shops continue. An admin can remove the ban: the products come back, but cancelled orders stay cancelled.
- A product weighs `weight_grams` (default 1000). A voucher does not lower the shipping cost, the seller does not get it, and a refund gives it back.
- The buyer chooses the courier at checkout. The seller ships with that courier and gives only the tracking number.
- An order keeps a copy of the delivery address. A seller sees it only after payment.
- A seller must ship within 3 days after payment (`order.ship_ttl_seconds`). Then the order is cancelled, the stock comes back, and the buyer gets a refund.
- The platform holds the money until the buyer confirms the receipt, or until 7 days after shipping (`order.auto_complete_seconds`). `GET /api/orders/_balance` shows the held and the released money of a shop. A shop pays its own vouchers, and the platform pays the platform vouchers.
- A buyer can ask for a return while the order is shipped. The seller approves it, or disputes it and then an admin decides. Without an answer in 3 days (`order.return_answer_seconds`) the buyer gets the refund.
- A payment that comes after the deadline is refunded.
- Refunds and payouts are only records. No payment provider moves real money yet.
- `workerorderexpiry` does all steps that depend on a deadline, so it must run.
- `per_user_limit` (1 to 5, default 1) limits how often one buyer can use a voucher. A cancelled order gives the use back.
- Vouchers and flash sales from before this rule belong to the platform. Those vouchers have no limit per buyer.
- There is no API to make an admin. Run this on the database: `update users set is_admin = true where username = '<name>';`
- The seed user `admin_storee` is an admin. Use it for development only.
