# Hosted checkout

The hosted checkout puts a SwipPay payment window in front of a buyer without the merchant handling
a TrxID themselves. The buyer pays with bKash, Nagad or Rocket, reads the TrxID out of the SMS, and
types it into the window; SwipPay matches it against the payment message the merchant's phone
received and either settles the order or says why not.

Two things make it safe to embed:

- **The browser never states the amount.** A checkout session is created on the server with one
  order and one amount. The page holds a token that stands for exactly that, so editing the page —
  or typing into the console — cannot ask for a cheaper payment than the shop quoted. A payment for
  a different amount fails (`amount_mismatch`) instead of settling.
- **The page key can only open a window.** A publishable key (`pk_`) carries the `checkout` scope
  alone. It cannot verify a payment, read a setting or touch a device. A secret key (`plx_`) is
  refused at the checkout endpoint, so a server key that ends up in HTML does not silently work.

## Two ways to put it on a page

### The snippet (a publishable key in the page)

```html
<script src="https://swippay.example/swippay.js"></script>
<button id="pay">Pay ৳1,250.00</button>
<script>
  document.getElementById("pay").addEventListener("click", function () {
    SwipPayCheckout.open({
      key: "pk_...",            // publishable key from Settings → API keys
      amount: 125000,           // paisa: ৳1,250.00 is 125000
      orderId: "A-1021",        // your own reference, shown to the buyer
      onResult: function (result) {
        if (result.status === "verified") location.href = "/thank-you";
      },
    });
  });
</script>
```

`open()` creates the session, then shows the checkout in a modal (the default) or a popup
(`mode: "popup"`). Options:

| Option | Meaning |
|---|---|
| `key` | Publishable key. Required unless `url` is given. |
| `amount` | Whole number of **paisa**. Required unless `url` is given. |
| `orderId` | Your order reference, 1–64 characters. Required unless `url` is given. |
| `url` | A checkout link your server already created. Skips session creation, so the key stays off the page. |
| `mode` | `"modal"` (default) or `"popup"`. A blocked popup falls back to the modal. |
| `onOpen` | Called with `{ url, token }` once the window is up. |
| `onResult` | Called with `{ status, result, token, reference, order_id, amount_paisa, state }`. |
| `onError` | Called with `{ message }` if the session could not be created. |
| `autoClose` | `false` keeps the window open after the result. Default closes it after 3.5 s. |

It returns a handle with `close()`.

The page needs to allow the script and the frame:

```
Content-Security-Policy: script-src ... https://swippay.example; frame-src https://swippay.example;
```

### Server-side creation (no key in the page)

First register the order and amount from your server with a secret key, then create
the session with the publishable key and open the link it returns:

```http
POST /v1/checkout/orders
Authorization: Bearer plx_...
Content-Type: application/json

{ "order_id": "A-1021", "amount": 125000 }
```

```http
POST /v1/checkout/sessions
Authorization: Bearer pk_...
Content-Type: application/json

{ "order_id": "A-1021", "amount": 125000 }
```

```js
SwipPayCheckout.open({ url: session.checkout_url, orderId: "A-1021" });
```

This keeps even the publishable key out of the browser. It is the better choice when the page is
public and long-lived, and it is the only choice if your shop already creates orders server-side.

Node.js (18+) server-side session creation with the built-in `fetch`:

```js
const response = await fetch("https://swippay.example/v1/checkout/sessions", {
  method: "POST",
  headers: {
    Authorization: `Bearer ${process.env.swippay_PUBLISHABLE_KEY}`,
    "Content-Type": "application/json",
  },
  body: JSON.stringify({ order_id: "A-1021", amount: 125000 }),
});
if (!response.ok) throw new Error(`SwipPay session failed: ${response.status}`);
const session = await response.json();
// Send session.checkout_url to the browser, or redirect the buyer to it.
```

PHP server-side session creation (plain PHP, no dependencies):

```php
<?php
$payload = json_encode(['order_id' => 'A-1021', 'amount' => 125000]);
$context = stream_context_create(['http' => [
    'method' => 'POST',
    'header' => "Authorization: Bearer " . getenv('swippay_PUBLISHABLE_KEY') . "\r\n" .
                "Content-Type: application/json\r\n",
    'content' => $payload,
    'timeout' => 15,
    'ignore_errors' => true,
]]);
$body = file_get_contents('https://swippay.example/v1/checkout/sessions', false, $context);
$status = (int) explode(' ', $http_response_header[0])[1];
if ($status !== 201) {
    http_response_code(502);
    exit('Could not start the SwipPay checkout.');
}
$session = json_decode($body, true);
// Redirect the buyer: header('Location: ' . $session['checkout_url']);
```

Webhook signature verification samples for Node.js and plain PHP live in
`docs/integrations/node-verify-webhook.mjs` and `docs/integrations/php-verify-webhook.php`.

## What the buyer sees

1. The merchant's shop name, shop logo and phone, the amount, and the order reference.
2. A provider choice (only the providers the platform has enabled) and one TrxID field.
3. A live answer: verified, still waiting for the payment, wrong amount, already used, or held for
   review.
4. On success, a receipt with the shop details (name, logo, phone, address and website), order,
   amount, provider, TrxID, the payer's number masked, the verification time, and a QR code that
   carries the receipt summary.

**Print / Save as PDF** prints the receipt only — no buttons, no form, no site chrome — using the
browser's own print-to-PDF. No PDF library is involved, so the buyer's page setup and scale are
respected.

## States

| State | Meaning |
|---|---|
| `OPEN` | Waiting for the buyer. `not_found` means the SMS has not reached SwipPay yet, and the buyer can try again. |
| `VERIFIED` | The payment was approved; the order is settled. |
| `REVIEW` | A real payment held for a merchant review; it can still be approved from the dashboard. |
| `FAILED` | A terminal refusal: wrong amount, an already-used TrxID, or a rejected payment. |
| `EXPIRED` | The link ran out of time (`swippay_CHECKOUT_TTL_MINUTES`, default 30). |

One session gets one decision. A second `verify` on a decided session answers 409 with the
decision instead of changing it, and the order state machine underneath is idempotent as well, so
a double click cannot settle twice.

## Notes and limits

- The buyer-facing copy is translated (English, Bangla, Spanish, Hindi and Urdu) and can be changed from the
  checkout header. The merchant name, logo and shop details come from the merchant profile unchanged.
- The shop logo is saved on the merchant profile as a PNG, JPEG or WebP data URL up to 300 KB. SVG and
  remote URLs are refused, so the checkout cannot load third-party images or scripts.
- A session is one payment attempt. A buyer who abandoned the window needs a new link; the token
  cannot be reused after a decision.
- The link carries the merchant's order reference, the amount and the masked payer, and nothing
  else — no merchant id, no key, no device.
- Sessions are deleted 30 days after they expire. The order, the transaction and the evidence rows
  are the real record and are kept under the normal retention rules.