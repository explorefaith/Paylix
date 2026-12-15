<?php
/**
 * Plugin Name: SwipPay for WooCommerce
 * Description: Add a SwipPay hosted-checkout button to an unpaid WooCommerce order and mark the order paid when SwipPay verifies the payment.
 * Version: 1.0.0
 * Author: SwipPay
 * Requires PHP: 7.4
 * Requires Plugins: woocommerce
 */

if (!defined('ABSPATH')) {
    exit; // Load only inside WordPress.
}

class SwipPay_WooCommerce
{
    const OPTION = 'swippay_woocommerce_settings';
    const TOKEN_META = '_swippay_checkout_token';
    const URL_META = '_swippay_checkout_url';
    private static bool $buttonRendered = false;

    public static function init(): void
    {
        add_action('admin_menu', [self::class, 'admin_menu']);
        add_action('admin_init', [self::class, 'register_settings']);
        add_action('wp_enqueue_scripts', [self::class, 'enqueue_assets']);
        add_action('woocommerce_order_details_after_order_table', [self::class, 'render_button']);
        add_action('woocommerce_before_pay_action', [self::class, 'render_button']);
        add_action('wp_ajax_swippay_create_session', [self::class, 'ajax_create_session']);
        add_action('wp_ajax_swippay_check_session', [self::class, 'ajax_check_session']);
    }

    private static function settings(): array
    {
        $saved = get_option(self::OPTION, []);
        return wp_parse_args(is_array($saved) ? $saved : [], [
            'api_base' => '',
            'publishable_key' => '',
            'secret_key' => '',
            'verified_status' => 'processing',
        ]);
    }

    private static function api_base(array $settings): string
    {
        return rtrim(trim((string) $settings['api_base']), '/');
    }

    public static function admin_menu(): void
    {
        add_submenu_page(
            'woocommerce',
            'SwipPay',
            'SwipPay',
            'manage_woocommerce',
            'swippay-settings',
            [self::class, 'render_settings_page']
        );
    }

    public static function register_settings(): void
    {
        register_setting('swippay_woocommerce', self::OPTION, [
            'type' => 'array',
            'sanitize_callback' => [self::class, 'sanitize_settings'],
            'default' => [],
        ]);
    }

    public static function sanitize_settings($input): array
    {
        $input = is_array($input) ? $input : [];
        return [
            'api_base' => esc_url_raw(trim((string) ($input['api_base'] ?? ''))),
            'publishable_key' => sanitize_text_field((string) ($input['publishable_key'] ?? '')),
            'secret_key' => sanitize_text_field((string) ($input['secret_key'] ?? '')),
            'verified_status' => sanitize_key((string) ($input['verified_status'] ?? 'processing')) ?: 'processing',
        ];
    }

    public static function render_settings_page(): void
    {
        if (!current_user_can('manage_woocommerce')) {
            return;
        }
        $settings = self::settings();
        $statuses = wc_get_order_statuses();
        ?>
        <div class="wrap">
            <h1>SwipPay</h1>
            <form method="post" action="options.php">
                <?php settings_fields('swippay_woocommerce'); ?>
                <table class="form-table" role="presentation">
                    <tr>
                        <th scope="row"><label for="swippay-api-base">SwipPay site URL</label></th>
                        <td>
                            <input id="swippay-api-base" class="regular-text" type="url" name="<?php echo esc_attr(self::OPTION); ?>[api_base]" value="<?php echo esc_attr($settings['api_base']); ?>" placeholder="https://swippay.example" />
                            <p class="description">The SwipPay web address. The plugin calls /v1/checkout/sessions on this URL.</p>
                        </td>
                    </tr>
                    <tr>
                        <th scope="row"><label for="swippay-publishable-key">Publishable key</label></th>
                        <td>
                            <input id="swippay-publishable-key" class="regular-text" type="text" name="<?php echo esc_attr(self::OPTION); ?>[publishable_key]" value="<?php echo esc_attr($settings['publishable_key']); ?>" placeholder="pk_..." autocomplete="off" />
                            <p class="description">A publishable key (pk_) from Settings → API keys. It is only sent from this server. Never paste a secret key (plx_) here.</p>
                        </td>
                    </tr>
                    <tr>
                        <th scope="row"><label for="swippay-secret-key">Secret key (server only)</label></th>
                        <td>
                            <input id="swippay-secret-key" class="regular-text" type="password" name="<?php echo esc_attr(self::OPTION); ?>[secret_key]" value="<?php echo esc_attr($settings['secret_key']); ?>" placeholder="plx_..." autocomplete="new-password" />
                            <p class="description">The secret key (plx_) stays only on this WordPress server. The plugin uses it to register each order and amount with SwipPay before opening checkout. Never expose it in a page.</p>
                        </td>
                    </tr>
                    <tr>
                        <th scope="row"><label for="swippay-verified-status">Status after verification</label></th>
                        <td>
                            <select id="swippay-verified-status" name="<?php echo esc_attr(self::OPTION); ?>[verified_status]">
                                <?php foreach ($statuses as $slug => $label) : ?>
                                    <?php $clean = str_replace('wc-', '', $slug); ?>
                                    <option value="<?php echo esc_attr($clean); ?>" <?php selected($settings['verified_status'], $clean); ?>><?php echo esc_html($label); ?></option>
                                <?php endforeach; ?>
                            </select>
                        </td>
                    </tr>
                </table>
                <?php submit_button(); ?>
            </form>
        </div>
        <?php
    }

    public static function enqueue_assets(): void
    {
        if (!function_exists('is_wc_endpoint_url')) {
            return;
        }
        if (!is_wc_endpoint_url('order-pay') && !is_wc_endpoint_url('view-order') && !is_wc_endpoint_url('order-received')) {
            return;
        }
        wp_enqueue_script(
            'swippay-woocommerce',
            plugins_url('assets/checkout.js', __FILE__),
            [],
            '1.0.0',
            true
        );
    }

    private static function configured(): bool
    {
        $settings = self::settings();
        return self::api_base($settings) !== '' && (string) $settings['publishable_key'] !== '' && (string) ($settings['secret_key'] ?? '') !== '';
    }

    public static function render_button($order): void
    {
        if (!$order instanceof WC_Order || !self::configured()) {
            return;
        }
        if (!$order->has_status(['pending', 'failed', 'on-hold'])) {
            return;
        }
        if (self::$buttonRendered) {
            return;
        }
        self::$buttonRendered = true;
        $nonce = wp_create_nonce('swippay_checkout_' . $order->get_id());
        ?>
        <div class="swippay-checkout" data-order="<?php echo esc_attr((string) $order->get_id()); ?>" data-nonce="<?php echo esc_attr($nonce); ?>" data-ajax="<?php echo esc_url(admin_url('admin-ajax.php')); ?>">
            <button type="button" class="button alt swippay-checkout-button">
                <?php echo esc_html(sprintf('Pay ৳%s with SwipPay', number_format((float) $order->get_total(), 2, '.', ','))); ?>
            </button>
            <p class="swippay-checkout-message" role="status"></p>
        </div>
        <?php
    }

    /**
     * Create a checkout session for an order and return its hosted URL.
     */
    public static function ajax_create_session(): void
    {
        $order = self::order_from_request();
        if (!$order) {
            wp_send_json_error(['message' => 'Order not found.'], 403);
        }
        $existingToken = (string) $order->get_meta(self::TOKEN_META);
        $existingUrl = (string) $order->get_meta(self::URL_META);
        if ($existingToken !== '' && $existingUrl !== '') {
            $session = self::read_session($existingToken);
            if (is_array($session) && ($session['state'] ?? '') === 'OPEN') {
                wp_send_json_success(['url' => $existingUrl, 'token' => $existingToken]);
            }
        }

        $settings = self::settings();
        $orderId = 'wc-' . $order->get_id();
        $amount = (int) round((float) $order->get_total() * 100);
        // Register the order server-side first with the secret key, so the
        // public publishable key cannot choose an amount.
        $reg = wp_remote_post(self::api_base($settings) . '/v1/checkout/orders', [
            'timeout' => 15,
            'headers' => [
                'Authorization' => 'Bearer ' . $settings['secret_key'],
                'Content-Type' => 'application/json',
            ],
            'body' => wp_json_encode(['order_id' => $orderId, 'amount' => $amount]),
        ]);
        if (is_wp_error($reg)) {
            wp_send_json_error(['message' => 'Could not reach SwipPay. Try again.'], 502);
        }
        $regCode = (int) wp_remote_retrieve_response_code($reg);
        if ($regCode < 200 || $regCode >= 300) {
            $regBody = json_decode((string) wp_remote_retrieve_body($reg), true);
            $regMessage = is_array($regBody) && !empty($regBody['error']) ? (string) $regBody['error'] : 'SwipPay could not register this order.';
            wp_send_json_error(['message' => $regMessage], 502);
        }
        $response = wp_remote_post(self::api_base($settings) . '/v1/checkout/sessions', [
            'timeout' => 15,
            'headers' => [
                'Authorization' => 'Bearer ' . $settings['publishable_key'],
                'Content-Type' => 'application/json',
            ],
            'body' => wp_json_encode([
                'order_id' => $orderId,
                'amount' => $amount,
            ]),
        ]);
        if (is_wp_error($response)) {
            wp_send_json_error(['message' => 'Could not reach SwipPay. Try again.'], 502);
        }
        $code = (int) wp_remote_retrieve_response_code($response);
        $body = json_decode((string) wp_remote_retrieve_body($response), true);
        if ($code < 200 || $code >= 300 || !is_array($body) || empty($body['checkout_url']) || empty($body['token'])) {
            $message = is_array($body) && !empty($body['error']) ? (string) $body['error'] : 'SwipPay could not open a checkout for this order.';
            wp_send_json_error(['message' => $message], 502);
        }
        $order->update_meta_data(self::TOKEN_META, sanitize_text_field((string) $body['token']));
        $order->update_meta_data(self::URL_META, esc_url_raw((string) $body['checkout_url']));
        $order->save_meta_data();
        wp_send_json_success(['url' => esc_url_raw((string) $body['checkout_url']), 'token' => sanitize_text_field((string) $body['token'])]);
    }

    /**
     * Read the session state from SwipPay and mark the order paid on VERIFIED.
     */
    public static function ajax_check_session(): void
    {
        $order = self::order_from_request();
        if (!$order) {
            wp_send_json_error(['message' => 'Order not found.'], 403);
        }
        $token = (string) $order->get_meta(self::TOKEN_META);
        if ($token === '') {
            wp_send_json_error(['message' => 'Start the SwipPay checkout first.'], 400);
        }
        $body = self::read_session($token);
        if (!is_array($body)) {
            wp_send_json_error(['message' => 'Could not read the SwipPay checkout.'], 502);
        }
        $state = (string) ($body['state'] ?? ($body['session']['state'] ?? ''));
        $session = isset($body['session']) && is_array($body['session']) ? $body['session'] : $body;
        if ($state === 'VERIFIED') {
            $settings = self::settings();
            $status = preg_replace('/^wc-/', '', (string) $settings['verified_status']);
            if (!$order->has_status($status)) {
                $reference = sanitize_text_field((string) ($session['reference'] ?? ''));
                $order->update_status($status, 'SwipPay verified this payment. Reference: ' . $reference);
            }
            wp_send_json_success(['state' => 'VERIFIED', 'message' => 'Payment verified. Order updated.']);
        }
        if ($state === 'FAILED' || $state === 'REVIEW' || $state === 'EXPIRED') {
            $message = $state === 'REVIEW'
                ? 'SwipPay is holding this payment for a manual review. We will update the order after review.'
                : ($state === 'EXPIRED' ? 'The SwipPay checkout link expired. Start it again.' : 'SwipPay did not verify this payment.');
            wp_send_json_success(['state' => $state, 'message' => $message]);
        }
        wp_send_json_success(['state' => $state ?: 'OPEN', 'message' => 'Waiting for the payment to be verified...']);
    }

    private static function read_session(string $token)
    {
        $settings = self::settings();
        $response = wp_remote_get(
            self::api_base($settings) . '/v1/checkout/sessions/' . rawurlencode($token),
            ['timeout' => 10]
        );
        if (is_wp_error($response)) {
            return null;
        }
        $code = (int) wp_remote_retrieve_response_code($response);
        if ($code === 410) {
            return ['state' => 'EXPIRED'];
        }
        if ($code < 200 || $code >= 300) {
            return null;
        }
        $body = json_decode((string) wp_remote_retrieve_body($response), true);
        return is_array($body) ? $body : null;
    }

    private static function order_from_request(): ?WC_Order
    {
        $orderId = isset($_POST['order_id']) ? absint($_POST['order_id']) : 0;
        $nonce = isset($_POST['nonce']) ? sanitize_text_field(wp_unslash($_POST['nonce'])) : '';
        if ($orderId <= 0 || !wp_verify_nonce($nonce, 'swippay_checkout_' . $orderId)) {
            return null;
        }
        $order = wc_get_order($orderId);
        return $order instanceof WC_Order ? $order : null;
    }
}

add_action('plugins_loaded', ['SwipPay_WooCommerce', 'init']);
