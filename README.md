# STORE NAME

A mobile-first shop for hoodies and polos, built with [Laravel Go](https://laravel.com/go) 0.3 (beta). Phones get the hanging rail from the first reference. From 1024px up, the same catalog is a pinned 3D rack, lookbook, masked wordmark, grid, newsletter, and black footer.

The wordmark comes from `STORE_NAME` in `.env`. The example value is `STORE NAME`.

## Run it

You need Go 1.27 or newer. Node is not required.

```sh
./dev
```

That copies `.env.example` if you do not have a `.env`, generates `APP_KEY`, migrates, seeds, and serves [http://127.0.0.1:8000](http://127.0.0.1:8000).

Set `ADMIN_PASSWORD` in `.env` before you open `/admin`. The catalog seed does not invent a password. Admin login compares the form with that variable only. When `APP_ENV=production`, an empty value or the example word `changeme` disables admin login, and `docker/start.sh` exits instead of booting.

Seeded discount code: `MILE10` (10% off). Shipping is ₦3,500, and delivery is free from ₦150,000. Both are editable under Admin → Settings, along with the letters copy, the letters image, and the Port Harcourt studio address and hours.

## Paystack test mode

Paystack uses one API host for test and live. Test mode is the key.

1. Create a test secret and public key in the [Paystack dashboard](https://dashboard.paystack.com/#/settings/developers).
2. Put them in `.env`:

```ini
PAYSTACK_PUBLIC_KEY=pk_test_your_public_key
PAYSTACK_SECRET_KEY=sk_test_your_secret_key
ADMIN_PASSWORD=a-long-unique-secret
APP_URL=http://127.0.0.1:8000
```

`.env.example` uses those Paystack placeholders. Replace them with the keys from the dashboard. Do not commit `.env`.

3. Restart `./dev`.
4. Check out. The test card is `4084 0840 8408 4081`, any future expiry, CVV `408`, PIN `0000`, OTP `123456`. See [Paystack's test payments](https://paystack.com/docs/payments/test-payments/).

Checkout redirects to Paystack and returns to `/checkout/callback`, which verifies the transaction and marks the order paid. Paystack also posts `charge.success` to `/paystack/webhook`. The webhook checks the `x-paystack-signature` HMAC-SHA512. Locally the browser callback is enough, because Paystack cannot reach your machine. For the webhook, expose the app (a tunnel, or a deployed URL) and set that URL in the Paystack dashboard. `APP_URL` must be the public origin you want Paystack to send the shopper back to.

Prices are stored in kobo and shown as naira (`₦89,000.00`). Paystack is charged the same kobo amount in `NGN`.

## Data

SQLite is the default:

```ini
DATABASE_URL=sqlite:storage/database.sqlite
```

Postgres is already registered. Point `DATABASE_URL` at it and migrate:

```ini
DATABASE_URL=postgres://postgres@127.0.0.1/store
```

```sh
go run . migrate --force
go run . db:seed
```

The bag lives in the session (database sessions, cookie id). Uploaded images go to `storage/app/public` and are served at `/storage/...`. Seeded garments and lookbook photos live in `public/`.

## Beta notes

Laravel Go 0.x can still change. A few choices are deliberate, not missing APIs:

- The storefront is server-rendered HTML (`resources/views`) plus `public/js/store.js`. New apps ship Inertia, React, and Vite. Views are a supported part of the framework, and they keep the rail and the scroll scenes in one small script with no Node build. `./dev` is one Go command because of that.
- `number.Cents` prints other currencies as `1,250.00 NGN`. Naira is formatted in `money.Naira` so the symbol sits in front and thousands are grouped.
- The desktop rack and the letters moment are pinned with a small scroll handler in `public/js/store.js`, the same idea as ScrollTrigger without shipping GSAP. `prefers-reduced-motion` turns the pins off and leaves a static page. The phone rail, the rack, and the bag drawer are damped springs: swipe velocity leans each garment, then it settles. Those loops stop when everything is still.
- Admin uploads accept PNG, JPEG, and WebP. The seeded placeholders are SVG (and the lookbook photos are JPEG) so the first paint does not need a database file.
- Customers can register, log in, and reset a password. Outside production the reset link is written to stderr instead of being emailed. Guest checkout still works. Admin stays a separate password, not a row in `users`.

## Tests

```sh
go test ./...
```

They use an in-memory SQLite database. Covered: cart totals (discount, and shipping kept out of the estimated total), checkout through a faked Paystack initialize and verify, the webhook signature, and the admin password.

The browser suite lives in `e2e/` (Playwright, its own `package.json`). It boots this app on a fresh SQLite file and runs the same shop flows on an iPhone 13 viewport and at 1440×900.

```sh
cd e2e && npm install && npx playwright test
```

## Deploy a binary

```sh
go build -o app .
```

Run it from a directory that contains `public/` and `storage/`. Set `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL`, `DATABASE_URL`, `ADMIN_PASSWORD`, and the Paystack keys. Listen on every interface:

```ini
SERVER_HOST=0.0.0.0
SERVER_PORT=8000
```

```sh
./app migrate --force
./app db:seed --force
./app
```

`docker/start.sh` does those three steps. `Dockerfile` builds that image. On Fly, Railway, Render, or a VPS, map the platform `PORT` onto `SERVER_PORT` (the start script does this) and put SQLite on a persistent disk, or use Postgres. Uploads on a single VM belong on a volume mounted at `storage/`. More than one instance should use Postgres and object storage; Laravel Go's `s3` disk reads the `AWS_*` variables.

Health check: `GET /up`.

## Admin

`/admin` covers products (name, category, colour word, price, fit, material, stock per size, front and back images, featured), orders and status, lookbook photos, newsletter addresses, shipping, the free-delivery threshold, the discount code, the letters copy, and the studio lines in the footer.

## Screenshots

`docs/screenshots/` has the mobile rail, quick view, added-to-cart state, bag, and admin, plus the desktop rack, the next scroll step, lookbook, letters, the letters image full-bleed, the grid, the newsletter, and the footer.
