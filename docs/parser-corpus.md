# Parser corpus

The parsers read payment SMS and decide what a message claims: which provider,
which TrxID, which amount, which payer and which reference. Getting one of those
wrong is the most expensive bug this project can ship — a wrong amount settles an
order that was never paid — so the wording each provider actually uses has to be
pinned down in one place, and every pattern change has to answer to it.

That place is `server/testdata/corpus/cases.json`.

## Why it exists

The bKash, Nagad and Rocket patterns were written from the shape of the messages
and then tested against messages written to match those same patterns. That is a
closed loop: it proves the code does what it was told, not that it was told the
right thing. The provider catalog has said so since day one — every entry is
`confirmed = false`, and the `sender_addresses` are placeholders.

The corpus breaks the loop. Each case is either:

- **`"source": "fake"`** — an invented message that mirrors the shape the patterns
  assume. Fine for regression, weak as evidence.
- **`"source": "real"`** — a message that came off a real phone and had its data
  replaced, with the wording left exactly as it arrived. This is the evidence.

A provider stays unconfirmed in the catalog until real cases for it exist and
have been signed off. `TestCorpusDoesNotClaimConfirmation` fails loudly if the
corpus grows real cases without that catalog, the docs and the migration being
updated together, so the state of "confirmed" cannot drift away from the evidence.

## Adding a real message

1. **Get the message off the phone.** Any message that arrived from the provider's
   own sender ID and reports a payment. OTP, PIN, balance and promotional
   messages are also useful — as refusals.

2. **Replace the data, keep the wording.** Exactly these parts change:

   | Field | Replace with | Why |
   |---|---|---|
   | Payer number | `01700000000` (or another 11-digit fake) | It is a real person's number |
   | TrxID | A fake of the *same length and character shape* | The length is part of what the parser checks |
   | Amount | A small round number (`Tk 500.00`) | Free to change; the parser only reads the format |
   | Reference | `order-<something>` | Often a shop's own order id |
   | Balance | `Tk 1,000.00` | It is the account's real balance |
   | Your own name, shop name, any address | A generic placeholder | — |

3. **Leave the rest alone.** The words around the data are the entire point:
   `received` vs `credited` vs `deposited`, `TrxID` vs `TxnID` vs `Transaction
   ID`, the currency marker (`Tk`, `BDT`, `৳`), the punctuation, the date layout,
   the trailing sentences, the Bangla phrases if any. If you rewrite the sentence
   to look like the parser's pattern, the case proves nothing.

4. **Do not fix typos.** A provider's odd spacing or inconsistent capitalisation
   is a fact about the message, and the parser has to survive it.

5. **Add the case** to `cases.json` with `"source": "real"`, a name that says what
   makes it interesting (`"bkash credited wording, ৳ marker"`), and the `expect`
   block that must come out. If the parser gets one of those fields wrong, leave
   the expectation as what a *human* reads in the message and let the test fail —
   that failure is the bug report.

6. **Run it:** `go test ./internal/parser/ -run TestCorpus -v`.

7. **If the parser is wrong**, fix `parser.go` (and the Rust core in
   `apps/mobile/rust/src/parser.rs`, which parses the same wording on the phone)
   until the case passes. Then bump `parser_version` in the provider catalog:
   `UPDATE provider_catalog SET parser_version = 'v2' WHERE provider = 'bkash';`

8. **Only after a set of real cases passes** for a provider, and you are satisfied
   they cover the wordings you actually receive, does the catalog entry get
   `confirmed = true`, in a migration, with `docs/monitoring.md` and this file
   updated. That flag is a claim about evidence; it is never set to make a badge
   look better.

## What a case may pin

```json
{
  "name": "bkash credited wording",
  "provider": "bkash",
  "sender_id": "bKash",
  "source": "fake",
  "body": "Tk 750.00 has been credited to your account from 01755667788. TrxID CREDITED1X.",
  "received_at": "2026-01-02T03:04:05Z",
  "expect": {
    "trx_id": "CREDITED1X",
    "amount_paisa": 75000,
    "sender_number": "01755667788",
    "reference": "order-credit",
    "timestamp_source": "message"
  }
}
```

Or, for a message that must be refused:

```json
{
  "name": "a balance-only message is not a payment",
  "provider": "bkash",
  "source": "fake",
  "body": "Your bKash account balance is Tk 500.00.",
  "received_at": "2026-01-02T03:04:05Z",
  "expect_error": "ErrNotReceived"
}
```

- `amount_paisa` is in paisa, so `Tk 750.00` is `75000`.
- `timestamp_source` is `message` when the text carried its own date and
  `received` when the parser fell back to the moment the phone reported it.
- `expect_error` names a parser sentinel: `ErrUnrecognized`, `ErrNotReceived`,
  `ErrSensitive` or `ErrUnknownProvider`. `sender_id` is documentation — the
  parser never takes the provider from the message; the server supplies it from
  the trusted sender list.
- A case either parses or refuses. Naming both is a mistake and fails the test.

## What this corpus does not cover

- **Trust.** Whether a sender is trusted is decided from the trusted sender list,
  never from the text. `sender_id` here only records where the message came from.
- **The phone's own parser.** `apps/mobile/rust/src/parser.rs` and the Kotlin
  fallback parse the same wording for display, with their own patterns. They can
  drift from the Go parser (the amount window already differs), and this corpus
  only guards the server. Running the same cases against the Rust parser is the
  next step.
- **Anything after the parse.** Amount ranges, fraud signals and the verification
  decision are covered by `docs/monitoring.md` and the integration tests.
- **Sender addresses.** The catalog's `sender_addresses` are still placeholders.
  Real sender IDs belong in the same sign-off, because a message that parses
  perfectly is worthless if it arrived from an address nobody trusts.
