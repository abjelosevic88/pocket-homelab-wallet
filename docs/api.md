# API

Everything is under `/api/v1`, JSON in and out, with a session cookie, a personal token (`Authorization: Bearer pwc_…`, Settings → API & shortcuts) or a Pocket Core link token. Amounts are minor units (cents). Times of passes are local where they happen: `2026-12-01T06:40`.

## Read

| | |
|---|---|
| `GET /summary` | today's passes, the next one, what runs out within your reminder days, gift cards with money left (Homepage, Pocket AI) |
| `GET /overview` | the home page: cards, IDs, upcoming passes, what runs out in 60 days, counts |
| `GET /cards?group=cards\|passes\|ids&kind=&q=&tag=&archived=only\|all&from=&to=&trip_id=&expiring=YYYY-MM-DD&sort=used\|name\|recent\|starts\|expires&limit=` | list |
| `GET /cards/{id}` | one card |
| `GET /cards/{id}/code.svg` | its barcode, black on white SVG |
| `GET /cards/{id}/images/front\|back\|logo` | its pictures |
| `GET /cards/{id}/balance` | a gift card's history |
| `GET /passes` | passes from now on (or `?from=&to=` / `?trip_id=`) — what Pocket Travel reads |
| `GET /day/YYYY-MM-DD` | the passes of one day — what Pocket Day reads |
| `GET /expiring?days=60&group=ids` | what runs out, with `days_left` — what Pocket Renewals reads |
| `GET /search?q=` | cards by name, shop, number, place or booking reference |
| `GET /kinds` | the kinds of cards and barcodes |

## Change

| | |
|---|---|
| `POST /cards` | `{"kind":"loyalty","name":"Lidl Plus","number":"4012345","code_format":"code128"}`; kinds: loyalty, membership, gift, ticket, boarding, id, passport, licence, insurance, other. `code_value` defaults to the number. Another app may send `source_ref` to add the same card only once |
| `PUT /cards/{id}` | any of the fields; `pinned`, `archived` |
| `DELETE /cards/{id}` | also takes its event off the calendar |
| `POST /cards/{id}/balance` | `{"delta":-1250,"note":"Coffee"}` |
| `PUT /cards/{id}/images/front\|back` | the body is a JPEG or PNG |
| `POST /cards/{id}/calendar` | put a pass on Pocket Calendar now (`?remove=1` takes it off) |
| `POST /cards/{id}/used` | count a time it was shown |
| `POST /import/pkpass` | the body is a .pkpass (or .pkpasses); a pass seen before is updated |
| `POST /import` | a Catima export (.zip or catima.csv), a CSV, a Pocket Wallet export or a .pkpass |
| `POST /scan` | the body is a photo; `{"found":{"format":"ean13","value":"…"}}` or `{"found":null}` |
| `POST /barcode` | `{"format":"qr","value":"…"}` → SVG, to preview |
| `POST /ai/read` | `{"text":"<booking email>"}` → a draft pass (not saved) |
| `POST /mail/scan` | look for passes in Pocket Email now |

Link tokens: `wallet:read` covers the reads above (not settings, export or the email look); `wallet:write` covers `POST /cards`, `PUT`/`DELETE /cards/{id}` of cards that app added, `POST /cards/{id}/balance` and `POST /import/pkpass`. `wallet:passes` opens only `GET /passes/offline`: the tickets and boarding passes of the next 30 days and the pinned passes that are not over, each with `code_svg` (the barcode as SVG), `ref`, `seat`, `gate` — for Pocket Hub to keep on a phone for when it is offline (`wallet:read` opens it too).

Pocket Move can copy your cards, passes and IDs out (`move:export`: `GET /export.json`, `GET /export.csv`, `GET /pocket/portable`) and bring them in (`move:import`: `POST /import`, `POST /import/pkpass`), only ever your own.

## Pocket Search, Pocket Day and Pocket Hub

Wallet answers three of the routes every Pocket app can offer (`docs/capabilities.md` in Pocket Core), so Pocket Search, Pocket Day and Pocket Hub find it on their own. Each has its own link scope that opens that one route and nothing else; a signed-in person or a personal token can call them too. Addresses (`url`) are paths in the app (`/cards/{id}`). None of them ever carries a card or document number, a barcode, a booking reference, a PIN or a security code, and the search never matches one.

| Route | Scope | What |
|---|---|---|
| `GET /pocket/search?q&limit` | `pocket:search` | `{items}`: cards, passes and IDs whose name, shop or issuer, kind, place, tags or notes have every word of `q`, the closest first and the archive last. Each has `id`, `title`, `kind` (loyalty card, membership card, gift card, ticket, boarding pass, ID card, passport, driving licence, insurance card, card), `snippet` (issuer · when and where for a pass · when it expires · what is left on a gift card), `date` (a pass: its day) and `url` |
| `GET /pocket/day/{date}?tz=` | `pocket:day` | `{date, summary, items}`: the tickets and boarding passes of that day (the same as `GET /day/{date}`, with `time`, `end` and the place or route in `sub`), the cards and IDs that expire that day (`kind: "expires"`) and what was spent from gift cards that day (`kind: "spent"`, `amount`, `currency`, the time in `tz`). `summary` is like "1 pass, Passport expires, 12.00 BAM spent from a gift card" |
| `GET /pocket/widget` | `pocket:widget` | `{line, metrics, items, url}`: today's and tomorrow's tickets and boarding passes (`detail` "Tomorrow 07:15 · SJJ Sarajevo → VIE Vienna"), then what expires in the next 60 days ("Expires in 12 days"), then gift cards with money left ("38.00 BAM left"). `line` is "Boarding pass for tomorrow 07:15", "Passport expires in 40 days" or empty |

There is no quick capture: a card or a pass needs its form.
