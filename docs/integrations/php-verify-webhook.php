<?php
/**
 * Verify a SwipPay webhook delivery in plain PHP. No dependencies.
 *
 * Usage at the top of your webhook endpoint:
 *
 *   require __DIR__ . '/php-verify-webhook.php';
 *   $rawBody = file_get_contents('php://input');
 *   $signature = $_SERVER['HTTP_X_swippay_SIGNATURE'] ?? '';
 *   $secret = getenv('swippay_WEBHOOK_SECRET');
 *   if (!swippay_verify_webhook($rawBody, $signature, $secret)) {
 *       http_response_code(400);
 *       echo json_encode(['error' => 'invalid signature']);
 *       exit;
 *   }
 *   // Deduplicate with $_SERVER['HTTP_X_swippay_DELIVERY'] in your database.
 *   $event = json_decode($rawBody, true);
 *   if (($event['event'] ?? '') === 'verification.verified') {
 *       // Mark the order paid using $event['data']['order_id'], trx_id and amount_paisa.
 *   }
 *   http_response_code(200);
 *   echo json_encode(['ok' => true]);
 */

/**
 * Header form: t=<unix seconds>,v1=<hex hmac>
 * Signed text: timestamp + "." + raw request body
 * HMAC: SHA-256 with the endpoint's signing secret.
 */
function swippay_verify_webhook(
    string $rawBody,
    string $signatureHeader,
    string $secret,
    int $toleranceSeconds = 300,
    ?int $now = null
): bool {
    if ($secret === '' || $signatureHeader === '') {
        return false;
    }
    $timestamp = null;
    $signature = null;
    foreach (explode(',', $signatureHeader) as $piece) {
        $parts = explode('=', trim($piece), 2);
        if (count($parts) !== 2) {
            continue;
        }
        if ($parts[0] === 't') {
            $timestamp = $parts[1];
        } elseif ($parts[0] === 'v1') {
            $signature = $parts[1];
        }
    }
    if ($timestamp === null || $signature === null || !ctype_digit($timestamp)) {
        return false;
    }
    $now = $now ?? time();
    if (abs($now - (int) $timestamp) > $toleranceSeconds) {
        return false;
    }
    $expected = hash_hmac('sha256', $timestamp . '.' . $rawBody, $secret);
    return hash_equals($expected, $signature);
}
