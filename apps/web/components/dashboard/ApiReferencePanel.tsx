"use client";

import { useState } from "react";

import { CopyButton, FilterChip, FilterBar, Notice, Panel, Table } from "@/components/ui/Primitives";

const BASE_URL = "https://swippay.vercel.app/backend";

/**
 * The developer surface, in one page.
 *
 * The ordering is deliberate: a reader who has never used the API should be able
 * to go from "what is this" to "it works in my checkout" without leaving the
 * page, and a reader whose integration just broke should find the failure they
 * are looking at in the troubleshooting table. Snippets are the same request
 * written for three runtimes, because the mistakes that cost an afternoon —
 * paisa versus taka, the proxied path, the CSRF-less write — are the same in all
 * of them.
 */
export function ApiReferencePanel() {
  const [tab, setTab] = useState<"start" | "verify" | "webhook" | "errors" | "trouble">("start");

  return (
    <div className="stack">
      <Panel title="The verify API" description="One endpoint decides whether a payment is real. Everything else is a read.">
        <FilterBar>
          <FilterChip active={tab === "start"} onClick={() => setTab("start")}>
            Getting started
          </FilterChip>
          <FilterChip active={tab === "verify"} onClick={() => setTab("verify")}>
            POST /v1/verify
          </FilterChip>
          <FilterChip active={tab === "webhook"} onClick={() => setTab("webhook")}>
            Webhooks
          </FilterChip>
          <FilterChip active={tab === "errors"} onClick={() => setTab("errors")}>
            Responses
          </FilterChip>
          <FilterChip active={tab === "trouble"} onClick={() => setTab("trouble")}>
            Troubleshooting
          </FilterChip>
        </FilterBar>

        {tab === "start" ? <GettingStarted /> : null}
        {tab === "verify" ? <VerifyReference /> : null}
        {tab === "webhook" ? <WebhookReference /> : null}
        {tab === "errors" ? <ResponseReference /> : null}
        {tab === "trouble" ? <Troubleshooting /> : null}
      </Panel>
    </div>
  );
}

function GettingStarted() {
  return (
    <div className="stack">
      <h3>1. Create a key</h3>
      <p>
        Open <strong>Developers → API keys</strong> and create one. The key is shown once and stored only as a hash, so
        a lost key is replaced rather than recovered. A key is scoped to this account and nothing else: it cannot read
        another merchant&rsquo;s payments, and it cannot change settings.
      </p>
      <CodeBlock
        label="Key format"
        language="text"
        code={`plx_<43 url-safe characters>     e.g. plx_JPXOg5jmQ2f8...`}
      />

      <h3>2. Call the base URL</h3>
      <p>
        Every request goes to the site&rsquo;s own proxy, which forwards to the API. Sending the key as a bearer token
        is the whole of the authentication.
      </p>
      <CodeBlock label="Base URL" language="text" code={BASE_URL} />

      <h3>3. Verify a payment</h3>
      <p>
        Your checkout asks the buyer for the TrxID from their payment SMS and posts it with the amount they say they
        paid. SwipPay answers from its own evidence — the SMS the paired phone uploaded — never from the request alone.
      </p>
      <CodeBlock
        label="curl"
        language="bash"
        code={`curl -X POST ${BASE_URL}/v1/verify \\
  -H "Authorization: Bearer $PAYLIX_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "provider": "bkash",
    "trx_id": "BKS10SI01",
    "amount": 125000,
    "order_id": "ORDER-1042"
  }'`}
      />

      <h3>4. Trust the answer, not the browser</h3>
      <p>
        <code>verified</code> is the only result that means the money is real. Everything else is a refusal with a
        reason, and the reason is in the body. Nothing in the request can force a status: <code>state</code> is decided
        entirely on the server.
      </p>
      <Notice>
        Amounts are <strong>paisa</strong>, not taka: 125000 is Tk 1,250.00. Sending taka here is the single most
        common integration bug, and it fails as <code>amount_mismatch</code> rather than a 400.
      </Notice>
    </div>
  );
}

function VerifyReference() {
  return (
    <div className="stack">
      <DocTable
        caption="Request body"
        columns={["Field", "Type", "Required", "Notes"]}
        rows={[
          ["provider", "string", "yes", "bkash, nagad or rocket. Which provider the payment was made with."],
          ["trx_id", "string", "yes", "1-64 characters from the buyer's SMS. Letters, digits, _ . : / - only."],
          ["amount", "integer", "yes", "The amount in paisa. Must equal the amount in the SMS."],
          ["order_id", "string", "yes", "Your own identifier for the order. 1-64 characters, same alphabet as trx_id."],
        ]}
      />
      <DocTable
        caption="Response"
        columns={["Field", "Type", "Notes"]}
        rows={[
          ["result", "string", "The decision. See Responses for every value."],
          ["state", "string", "The payment state the server stored, which may outlive this one call."],
          ["amount_paisa", "integer", "The amount SwipPay read from the SMS, not the amount you sent."],
          ["risk_level", "string", "none, low, medium, elevated, high or critical."],
          ["risk_score", "integer", "0-100. Higher means more signals fired."],
          ["confidence", "string", "observed (read from a real message), derived, inferred or unconfirmed."],
          ["reasons", "string[]", "Present when something refused or held the payment, one reason per entry."],
        ]}
      />
      <h3>Node</h3>
      <CodeBlock
        label="verify.mjs"
        language="javascript"
        code={`export async function verifyPayment({ trxId, amountTaka, orderId }) {
  const response = await fetch("${BASE_URL}/v1/verify", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: \`Bearer \${process.env.PAYLIX_KEY}\`,
    },
    body: JSON.stringify({
      provider: "bkash",
      trx_id: trxId,
      // Paisa, not taka: the API only ever speaks the smallest unit.
      amount: Math.round(amountTaka * 100),
      order_id: orderId,
    }),
    // The first call can wake a sleeping server, so allow for it.
    signal: AbortSignal.timeout(60_000),
  });

  const body = await response.json();
  if (response.status === 401) throw new Error("Your SwipPay API key is wrong or revoked.");

  // Only this one result means the money is real.
  return body; // { result, state, amount_paisa, risk_level, confidence, reasons? }
}`}
      />
      <h3>PHP</h3>
      <CodeBlock
        label="verify.php"
        language="php"
        code={`<?php
$payload = [
    'provider' => 'bkash',
    'trx_id'   => $trxId,
    'amount'   => (int) round($amountTaka * 100), // paisa
    'order_id' => $orderId,
];

$ch = curl_init('${BASE_URL}/v1/verify');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_TIMEOUT => 60,
    CURLOPT_HTTPHEADER => [
        'Content-Type: application/json',
        'Authorization: Bearer ' . getenv('PAYLIX_KEY'),
    ],
    CURLOPT_POSTFIELDS => json_encode($payload),
]);
$body = json_decode(curl_exec($ch), true);
curl_close($ch);

if (($body['result'] ?? '') === 'verified') {
    // mark the order paid
}`}
      />
    </div>
  );
}

function WebhookReference() {
  return (
    <div className="stack">
      <p>
        A webhook tells your system when a payment becomes verified without polling. Configure the URL under{" "}
        <strong>Developers → Webhook</strong>; the secret is shown once and can be rotated at any time. The delivery
        log on that page shows every attempt with its status and response body, and can replay one.
      </p>
      <h3>Signature</h3>
      <p>
        Every delivery carries <code>X-SwipPay-Signature</code>, an HMAC-SHA256 of the raw request body, hex encoded,
        keyed with your signing secret. Compute it over the bytes you received, before parsing JSON, and compare with a
        constant-time function.
      </p>
      <CodeBlock
        label="Node (Express)"
        language="javascript"
        code={`import crypto from "node:crypto";

app.post("/swippay/webhook", express.raw({ type: "application/json" }), (req, res) => {
  const received = req.header("X-SwipPay-Signature") ?? "";
  const expected = crypto
    .createHmac("sha256", process.env.PAYLIX_WEBHOOK_SECRET)
    .update(req.body) // the raw bytes, not a re-serialised object
    .digest("hex");

  const same =
    received.length === expected.length &&
    crypto.timingSafeEqual(Buffer.from(received), Buffer.from(expected));
  if (!same) return res.status(401).send("bad signature");

  const event = JSON.parse(req.body.toString("utf8"));
  // event.event is "payment.verified" or "webhook.test"
  // event.data carries the trx_id, the amount and your order_id
  res.status(200).send("ok"); // any 2xx stops the retries
});`}
      />
      <Notice>
        Answer with a 2xx quickly. A non-2xx is retried with backoff, and a delivery can arrive more than once, so treat
        the event id as an idempotency key. Use <strong>Send test event</strong> on the Webhook page to prove your
        signature check before a real payment depends on it.
      </Notice>
    </div>
  );
}

function ResponseReference() {
  return (
    <div className="stack">
      <DocTable
        caption="result values"
        columns={["result", "What it means"]}
        rows={[
          ["verified", "The SMS exists, the amount matches, the sender is trusted and the checks passed. The only success."],
          ["not_found", "No message with that TrxID has arrived. Usually the phone has not uploaded it yet — retry."],
          ["amount_mismatch", "A message with that TrxID exists but its amount differs from the one you sent."],
          ["already_used", "That TrxID has already been claimed by an order. Do not ship twice."],
          ["under_review", "Held for a human: a reference mismatch, a restricted payer, or a risk signal."],
          ["rejected", "Refused. The reasons array says why."],
          ["fraud_suspected", "A duplicate or a reused payment. Treat as hostile until reviewed."],
        ]}
      />
      <DocTable
        caption="HTTP status codes"
        columns={["Status", "Meaning"]}
        rows={[
          ["200", "The request was understood. Read result — a refusal is still a 200."],
          ["400", "Malformed body, unknown provider, or an amount that is not a positive integer."],
          ["401", "Missing, wrong or revoked API key."],
          ["403", "The key is valid but not allowed to do this."],
          ["429", "Rate limited: 120 verify calls a minute per account."],
          ["5xx", "SwipPay failed. Retry with backoff; the payment is not lost."],
        ]}
      />
    </div>
  );
}

function Troubleshooting() {
  return (
    <div className="stack">
      <Notice>
        Start with the shape of the failure: a refusal the API explains is a request problem, and an empty{" "}
        <code>not_found</code> is a phone problem.
      </Notice>
      <DocTable
        caption="Symptom → cause → fix"
        columns={["Symptom", "Cause", "Fix"]}
        rows={[
          [
            "Every call answers not_found",
            "No phone is uploading, or the phone is paused or revoked.",
            "Open Devices → Connected phone. Running 0 means no phone can send anything.",
          ],
          [
            "not_found only for some senders",
            "That sender is not in the phone's trusted list, so its messages are refused.",
            "Devices → Trusted senders, and add it from the app's inbox picker.",
          ],
          [
            "The app says the device signature is invalid",
            "The app is signing a different path from the one the server checks — usually because a proxy in front of the API rewrites the path.",
            "Sign the path after the base URL, not the whole URL. The Android client signed /backend/v1/... while the API checked /v1/... .",
          ],
          [
            "amount_mismatch on a real payment",
            "Taka sent where paisa was expected, or a different amount than the SMS.",
            "Multiply by 100. The response's amount_paisa shows what was actually received.",
          ],
          ["401 device is invalid or revoked", "The phone's pairing was revoked.", "Pair the phone again from Devices → Pair phone."],
          [
            "403 this phone is paused",
            "The phone was paused from the dashboard.",
            "Devices → Connected phone → Resume.",
          ],
          [
            "Webhook never arrives",
            "The endpoint is not publicly reachable, is switched off, or answered non-2xx.",
            "Check the delivery log's status_code and error, then replay it.",
          ],
          [
            "Webhook signature check fails",
            "The body was parsed and re-serialised before hashing, or the raw body was not captured.",
            "Hash the raw bytes. In Express use express.raw(), not express.json().",
          ],
          [
            "Everything is slow the first time",
            "The free hosting plan sleeps when idle.",
            "Allow a 60-second timeout on the first call of the day.",
          ],
        ]}
      />
    </div>
  );
}

/** A documentation table: headings and rows given by the caller, nothing inferred. */
function DocTable({ caption, columns, rows }: { caption: string; columns: string[]; rows: string[][] }) {
  return (
    <Table label={caption}>
      <thead>
        <tr>
          {columns.map((column) => (
            <th scope="col" key={column}>
              {column}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={row.join("|")}>
            {row.map((cell, index) => (
              <td key={`${index}-${cell.slice(0, 12)}`} className={index === 0 ? "mono" : undefined}>
                {cell}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </Table>
  );
}

function CodeBlock({ label, language, code }: { label: string; language: string; code: string }) {
  return (
    <div className="code-block">
      <div className="code-block-head">
        <span className="data-meta">{label}</span>
        <CopyButton value={code} label="Copy" />
      </div>
      <pre className="code-block-body" data-language={language}>
        <code>{code}</code>
      </pre>
    </div>
  );
}
