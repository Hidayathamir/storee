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

Usernames are case-insensitive at registration and login. A new username has 3 to 30 letters, digits, dots or underscores. The migration stops if two active accounts have the same lowercase name. Rename one of them first, then run `make migrate` again.

To request a verification link, send `POST /api/users/_resend_verification` with `{"email":"user@example.org"}`. A valid request returns `202` for unknown, verified and unverified addresses. Unverified accounts can receive one email per minute. A resend preserves a valid link and its expiry. Expired links are replaced with a link valid for 24 hours. Keep the producer and email consumer running.

A user who forgot the password sends `POST /api/users/_forgot_password` with the email. The answer is always `202`, so it does not tell who has an account. The email has the username and a link to the page `EMAIL_PASSWORD_RESET_URL` of the website. The link works one time, for one hour, and at most one email goes out per minute. A new password signs the user out on every device.

A login lasts 30 days (`auth.jwt.expire_seconds`). A new password or a ban ends it at once. Without `AUTH_JWT_SECRET`, each new development container has its own key, so everybody must log in again. To keep the logins, put `AUTH_JWT_SECRET=<a long random text>` in `.env` (git ignores this file).

Use `APP_ENV=development DEV_INFRA=1 make run-all` to publish development services on loopback. Use the same flag with `make stop-all`. Live tests require `E2E_DISPOSABLE=1 make e2e-full` and use separate stores. Add `E2E_RUN=<pattern>` to run only the matching tests. `E2E_DISPOSABLE=1 bash scripts/dev/e2e.sh serve` only starts this separate shop with example data; `npm run test:e2e:all` in `storee-web` uses it. Add `BUILD_CPUS=2` to any command that builds the images when the computer gets too hot; the default uses all cores.

## Release checklist

Release `storee` and `storee-web` together. Run the commands in the `storee` folder on the server. They use the default project name `storee`.

### 1. Check the running shop

Each query must return no rows.

```bash
db() { docker compose -p storee exec -T postgres psql -U postgres -d storee "$@"; }

# Names that differ only by case. The migration stops on them, and the shop stays down.
db -c "select lower(username), count(*) from users where deleted_at is null group by 1 having count(*) > 1"

# Open orders with items of several shops, from before one order per shop.
db -c "select o.id, o.status from orders o join order_items i on i.order_id = o.id where o.status in ('pending_payment', 'paid', 'shipped') group by o.id having count(distinct coalesce(i.seller_id, 0)) > 1"
```

- Rename one account of each pair.
- Finish or cancel the orders with several shops. After the upgrade one seller can ship the whole order, and its money is in no seller balance, so the sellers must be paid by hand.
- Tell the sellers: paid orders that are not shipped get 3 new days, then the buyer gets a refund.

### 2. Set the configuration

Put these in `.env`:

- `AUTH_JWT_SECRET`: random, 32 bytes or more. A new value signs out all users.
- `WEB_CORS_ALLOWED_ORIGINS`: the address of `storee-web`.
- `AWS_EXTERNAL_ENDPOINT`: the public address of the API, without a path.
- `WEB_TRUSTED_PROXIES`: the address or range of the reverse proxy, as the API sees it. The proxy must set `X-Real-IP` to the address of the client. Without this all users share one request limit.
- `APP_BIND_ADDRESS=127.0.0.1`, when the proxy runs on the same server. Then nobody can go around the proxy. `WEB_TRUSTED_PROXIES` is then the Docker network of the API: `docker network inspect storee_default -f '{{(index .IPAM.Config 0).Subnet}}'` (start the stack once to create it).
- The reverse proxy in front of the API must pass WebSocket upgrades (`/api/chats/_ws`), or new chat messages take a few seconds.
- `EMAIL_SMTP_HOST`, `EMAIL_SMTP_PORT`, `EMAIL_SMTP_USERNAME`, `EMAIL_SMTP_PASSWORD`, `EMAIL_FROM`: a real mail server.
- `EMAIL_VERIFICATION_URL`: the page of the website that the link in the first email opens, for example `https://shop.example/auth/verify-email`.
- `EMAIL_PASSWORD_RESET_URL`: the page of the website for a new password, for example `https://shop.example/auth/reset-password`.

The API and `storee-web` must be on the same site (for example `api.example.com` and `www.example.com`), or the login cookie does not work.

### 3. Build, stop and back up

The shop still runs during the build. It is down from the `stop` command until the end of step 4.

```bash
git rev-parse HEAD > ../storee-old-version
git pull --ff-only
docker compose -p storee build

docker compose -p storee stop webserver
sleep 30   # the workers finish the open events
db -c "select status, count(*) from outboxes where status <> 'produced' group by 1"
docker compose -p storee exec -T kafka kafka-consumer-groups --bootstrap-server localhost:29092 --all-groups --describe
```

If both checks are good, continue:

```bash
docker compose -p storee stop workerconsumer workerproducer workerorderexpiry workeridempotencycleaner

docker compose -p storee exec -T postgres pg_dump -U postgres -Fc storee > ../storee-backup.dump
docker compose -p storee exec -T postgres pg_restore --list < ../storee-backup.dump | tail -3
```

- The first check must return no rows, and `LAG` must be 0 on each line. No lines at all is also correct. If not, wait and run both checks again before you stop the workers.
- A `dead` event could not be sent. Read its `last_error` before you continue.
- The last command must show a list. If it gives an error, the backup is not good: stop here.
- The backup has the database only. The upgrade does not change the photos.

### 4. Upgrade

```bash
make run-all
docker compose -p storee ps -a
```

- `migrate` must show `Exited (0)`, and all other services must be `Up`. `workerorderexpiry` must run, or no refund and no payout happens.
- If `migrate` failed, read `docker compose -p storee logs migrate`, correct the data, and run `make run-all` again.
- As an admin, call `POST /api/products/_reindex` one time, or old products have no sold count in the search.
- Release `storee-web`.

### 5. Check the new version

```bash
db -c "update users set is_admin = true where username = '<name>'"
```

- Log in on `storee-web`, open an old order, search for a product, and send a chat message. With the chat open in two browsers, the message must appear in about one second.
- Log in as the admin, and open the "Chat reports" and "Banned users" pages.

### 6. Go back to the old version

Do this only if the new version cannot be corrected. **All orders, payments and messages from after the backup are lost.**

```bash
docker compose -p storee stop webserver workerconsumer workerproducer workerorderexpiry workeridempotencycleaner
docker compose -p storee exec -T postgres pg_dump -U postgres -Fc storee > ../storee-new-data.dump
db -d postgres -c "drop database storee with (force)" -c "create database storee"
docker compose -p storee exec -T postgres pg_restore -U postgres -d storee --exit-on-error < ../storee-backup.dump
git checkout "$(cat ../storee-old-version)"
make run-all
```

Release the old `storee-web` too. `storee-new-data.dump` keeps the lost data, so you can read it later.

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
| Pay out the money of a shop | no | own | no |
| Reply to a review | no | own products | no |
| Delete a review | own | no | all |
| Manage categories, rebuild the search index | no | no | yes |
| See draft products | no | own, with `seller_id` in the list and search | all, with `seller_id` in the list and search |

- A shop voucher discounts only the items of that shop. A platform voucher discounts the whole cart.
- A checkout makes one order per shop. One payment covers all of them, so they are paid, cancelled or expired together. Each seller then ships only their own order.
- A buyer can cancel a paid order until the seller ships it. Only this order is cancelled, the stock and the voucher use come back, and the buyer gets a refund.
- A seller cannot buy their own products.
- Only a buyer with a completed order can review the product, once (`GET /api/products/{id}/reviews/_mine` tells it). The review can have 5 photos (JPEG, PNG, WebP or GIF, up to 10 MB each); they are public. The seller of the product can write one reply and change it later. The seller gets a notification about a new review, but not when the buyer changes it. The buyer gets a notification about the first reply. An admin can delete any review. Everyone can filter the reviews of a product by stars and by photos (`?rating=5&with_photos=true`). `GET /api/products/_reviews?unanswered=true` lists the reviews that a seller must still answer.
- Each shop has a public page. `GET /api/users/{id}/shop` gives its description, its number of active products and followers, and its rating: the average of all reviews of its products. A banned shop shows only its name.
- The buyer pays shipping for each shop: price per kilogram (rounded up) by courier and by the zone of the buyer's province. The prices in `internal/entity/shipping_entity.go` are examples, not real courier prices. An unknown province gets the highest price.
- Chat (`/api/chats`): a user can write to a shop that has an active product. A shop can write only to a user who wrote to it or ordered from it. Two users with a chat or an order can always write to each other. Only the two users see the messages, except after a report. A message can show one active product of the two users. A photo (JPEG, PNG, WebP or GIF, up to 10 MB) is its own message; the private bucket `chat-photo` keeps it, and the API shows it only to the two users, and to an admin after a report. The web page keeps a WebSocket open (`/api/chats/_ws`). It gets a signal, without content, when a chat changed or a notification is new, and then loads it from the API. Without the connection the page asks every few seconds. A ban or logout ends the connection within 30 seconds. A reverse proxy in front of the API must pass WebSocket upgrades.
- The search accepts one or two typing errors in the name of a product. Words of the description must match exactly.
- `sold_count` of a product is the number of units in completed orders. `GET /api/products/_search?sort=best_selling` sorts by it.
- `GET /api/products/_recommended` mixes the best sellers of all categories. A category gets more places when the user viewed, saved or bought its products. With `product_id` it returns best sellers of the same category. Sold out products are left out.
- `GET /api/products/_viewed` lists the last 50 products that a signed-in user opened. The website sends `POST /api/products/{id}/views` when a product page opens.
- Block: a user can block a chat partner. Then neither of them can send messages to the other. Old messages stay, and orders still work.
- Report: a user can report a partner who wrote to them (spam, fraud, abuse or other). An admin then sees the last 50 messages before the report, with their photos, but no later ones. Each user can have one open report about the same partner. To resolve a report only closes it; it does not ban the user.
- Product report: a user can report a product (prohibited, counterfeit, misleading, offensive or other), with one open report per product. An admin closes the report, or removes the product with a reason. The seller gets a notification with the reason. Nobody can buy a removed product, and only an admin can put it back. Orders from before the removal go on.
- Ban: an admin gives a reason. The user is signed out at once, and the login shows the reason. The products of the shop are hidden, and nobody can buy them. `workerorderexpiry` cancels and refunds the paid orders of the shop that are not shipped, also an order that is paid after the ban. Shipped orders continue, and an admin decides the returns. The purchases of the banned user at other shops continue. An admin can remove the ban: the products come back, but cancelled orders stay cancelled.
- A product weighs `weight_grams` (default 1000). Only a free shipping voucher lowers the shipping cost, the seller does not get it, and a refund gives it back.
- The buyer chooses the courier at checkout. The seller ships with that courier and gives only the tracking number.
- Delivery tracking is simulated, because there is no real courier: `workerorderexpiry` moves each shipped parcel one step every 60 seconds (`order.courier_step_seconds`): picked up, on the way to the city, out for delivery, delivered. The buyer gets a notification at the delivery, and still confirms the receipt. `GET /api/orders/{id}/shipments` has the steps in `events`.
- An order keeps a copy of the delivery address. A seller sees it only after payment.
- A seller must ship within 3 days after payment (`order.ship_ttl_seconds`). Then the order is cancelled, the stock comes back, and the buyer gets a refund.
- The platform holds the money until the buyer confirms the receipt, or until 7 days after shipping (`order.auto_complete_seconds`). `GET /api/orders/_balance` shows the held and the released money of a shop, and what is still available after payouts. A shop pays its own vouchers, and the platform pays the platform vouchers.
- `GET /api/orders/_dashboard?days=7` (7, 30 or 90) shows a seller the sales of the own shop per day, the period before it, the 5 best products, and what waits for the seller: orders to ship, returns, reviews without a reply, and active products without stock. A sale is a paid order that was not cancelled or refunded. It counts on the day of payment in UTC+7, without shipping and minus the vouchers of the shop, so it agrees with the balance. The best products use the item prices before vouchers.
- A buyer can ask for a return while the order is shipped. The seller approves it, or disputes it and then an admin decides. An admin must give a reason (`note`), and the buyer and the seller can read it. Without an answer of the seller in 3 days (`order.return_answer_seconds`) the buyer gets the refund. The buyer can add 5 photos (`POST /api/orders/{id}/return/photos`). Only the buyer, the seller and an admin can see them.
- A payment that comes after the deadline is refunded.
- A seller moves available money to a bank account with `POST /api/payouts` (10,000 rupiah or more) and sees the list with `GET /api/payouts`. The client sends a `request_id`, so a request that is sent twice makes one payout. The list and the logs never show the full account number. With `from_payout_id` the payout uses the bank account of an earlier payout, because the API shows only its last digits.
- Refunds and payouts are only records. No payment provider moves real money yet.
- Request limits are on (`ratelimit.*`): one address can send 30 requests per minute to register, log in, verify an email, reset a password or confirm a payment, and can try one username 10 times in 5 minutes. Set `RATELIMIT_ENABLED=false` to turn them off for tests.
- `workerorderexpiry` does all steps that depend on a deadline, so it must run.
- A free shipping voucher (`discount_type` `shipping`) lowers the shipping cost by at most `discount_value`. Only an admin can make one, and the platform pays for it. A buyer can use one free shipping voucher (`shipping_voucher_code`) and one discount voucher (`voucher_code`) in the same checkout.
- A buyer can buy a part of the cart: `item_ids` in `POST /api/orders`, `POST /api/cart/preview` and `GET /api/cart/vouchers`. Without it, all items count. The other items stay in the cart.
- A buyer pays only the total that they saw: the website sends it as `expected_total` in `POST /api/orders`. With another total the API answers 409 `price changed during checkout`, and no order is made. Without the field there is no check.
- A phone number in an address has 9 to 16 digits, and `+` can be the first character.
- `GET /api/cart/vouchers` lists the vouchers of the platform and of the shops in the cart, with the money that each one saves now. Vouchers that the buyer used up are left out. A voucher that the cart cannot use yet has a reason.
- `per_user_limit` (1 to 5, default 1) limits how often one buyer can use a voucher. A cancelled order gives the use back.
- A voucher code has only letters and digits. It is saved in capitals, and the buyer can type it in any case. One code exists one time on Storee.
- A voucher can start later (`starts_at`), and a percent voucher can have a maximum discount (`max_discount`, 0 means no maximum).
- After the first use of a voucher, only its limit (not below the uses) and its end can change.
- `GET /api/users/:id/vouchers` shows the vouchers of a shop that work now. A guest can read it.
- Flash sale: the price and the stock are at least 1, and the sale ends in the future. A variant is in one flash sale at a time. A sold out sale gives the normal price again. A variant shows `flash_ends_at` and `flash_available`.
- `GET /api/products?on_sale=true` lists only products in a flash sale that runs now.
- Bundle deal: a seller chooses products, a minimum quantity (2 to 100) and a percent, for example "buy 3, get 10% off". Different products of the deal count together. A product is in one deal at a time. The shop pays the discount. Units at a flash price do not count, and vouchers use the price after the deal. A seller can change a planned deal completely. In a running deal the start and the discount stay, the end can only move earlier, and the name and the products can change. An ended deal cannot change. Orders keep the discount that they got.
- Vouchers and flash sales from before this rule belong to the platform. Those vouchers have no limit per buyer.
- There is no API to make an admin. Run this on the database: `update users set is_admin = true where username = '<name>';`
- The seed user `admin_storee` is an admin. Use it for development only.
