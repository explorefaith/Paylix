# SwipPay for WooCommerce

A small, dependency-free WordPress plugin that adds a **Pay with SwipPay** button to an unpaid
WooCommerce order. The button asks the WordPress server to create a hosted checkout session with the
order total, opens the checkout in a new tab, and checks the session every few seconds. When SwipPay
reports `VERIFIED`, the order moves to the chosen status (default `processing`).

It uses only the publishable key (`pk_`). The key stays on the server and never reaches the browser.
The plugin does not move money and does not change the way WooCommerce takes payment.

## Install

1. Copy the `woocommerce` folder into `wp-content/plugins/swippay-woocommerce` (or zip it and upload
   it under Plugins → Add New → Upload Plugin).
2. Activate **SwipPay for WooCommerce** and keep WooCommerce active.
3. In WordPress admin, open **WooCommerce → SwipPay** and set:
   - **SwipPay site URL**: the public SwipPay web address, for example `https://swippay.example`.
   - **Publishable key**: a `pk_` key from the SwipPay dashboard (Settings → API keys).
   - **Status after verification**: the order status to set after a verified payment.
4. Open an unpaid order's payment page or the customer's order view. The SwipPay button appears
   while the order is pending, failed or on hold.

## Notes and limits

- The order reference sent to SwipPay is `wc-<order id>`, so one order keeps one reference.
- The plugin does not receive a webhook. It reads the checkout session state from SwipPay over HTTPS.
  Add a webhook in the SwipPay dashboard if you also want a server-to-server notification.
- A `REVIEW` result leaves the order unpaid and shows a message. Approve or reject it in the SwipPay
  dashboard, then the buyer can check again.
- This plugin was checked with PHP syntax review only where no PHP binary was available. Test it on
  a staging WordPress site before production.
