/*! SwipPay hosted checkout — embed snippet.
 *
 * A merchant pastes one script tag and a few lines:
 *
 *   <script src="https://swippay.example/swippay.js"></script>
 *   <button onclick="SwipPayCheckout.open({ key: 'pk_...', amount: 125000, orderId: 'A-1021' })">
 *     Pay ৳1,250.00
 *   </button>
 *
 * `amount` is in paisa — ৳1,250.00 is 125000 — and `orderId` is the shop's own
 * reference, which the buyer sees on the receipt. The amount is stored against
 * the order by the server, so the browser can never ask for a cheaper payment
 * than the shop quoted; a page that has been edited still settles the price the
 * shop asked for or nothing at all.
 *
 * `key` is a publishable key (`pk_`), which may only open a checkout session. To
 * keep even that off the page, create the session from your own server with the
 * same key and pass the link it returns:
 *
 *   SwipPayCheckout.open({ url: session.checkout_url })
 *
 * Either way the checkout runs in its own frame or window, and the page learns
 * the outcome through onResult. Nothing else on the page is touched.
 *
 * The page needs to allow this: a Content-Security-Policy on your shop has to
 * include `script-src https://swippay.example` and `frame-src https://swippay.example`.
 */
(function () {
  "use strict";

  var script = document.currentScript;
  var origin = "";
  try {
    origin = (script && script.getAttribute("data-origin")) || new URL(script.src).origin;
  } catch {
    origin = window.location.origin;
  }

  /** Matches the checkout page: long enough to read the confirmation. */
  var CLOSE_DELAY_MS = 3500;

  function fail(options, message) {
    if (typeof options.onError === "function") options.onError({ message: message });
    else if (window.console && window.console.error) window.console.error("[SwipPay] " + message);
  }

  function problemWith(options) {
    if (!options || typeof options !== "object") return "SwipPayCheckout.open needs an options object";
    if (options.url) {
      return typeof options.url === "string" && options.url.length > 0 ? "" : "url must be a checkout link";
    }
    if (typeof options.key !== "string" || options.key.indexOf("pk_") !== 0) {
      return "SwipPayCheckout.open needs a publishable key (pk_...) or a checkout url";
    }
    if (typeof options.orderId !== "string" || options.orderId.length < 1 || options.orderId.length > 64) {
      return "orderId must be 1 to 64 characters";
    }
    if (
      typeof options.amount !== "number" ||
      !isFinite(options.amount) ||
      Math.floor(options.amount) !== options.amount ||
      options.amount <= 0
    ) {
      return "amount must be a whole number of paisa (৳1,250.00 is 125000)";
    }
    return "";
  }

  function createSession(options) {
    return fetch(origin + "/backend/v1/checkout/sessions", {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: "Bearer " + options.key },
      body: JSON.stringify({ order_id: options.orderId, amount: options.amount }),
    }).then(function (response) {
      return response.json().then(
        function (data) {
          if (!response.ok) throw new Error((data && data.error) || "SwipPay refused to open a checkout");
          return data;
        },
        function () {
          throw new Error("SwipPay answered with something that was not a checkout");
        },
      );
    });
  }

  /** The token inside a checkout link, so a message can be matched to it. */
  function tokenOf(url) {
    var match = /\/checkout\/([^/?#]+)/.exec(url);
    return match ? match[1] : "";
  }

  /* The modal is built with inline styles so that a shop does not have to adopt
     SwipPay's CSS to sell through it. */
  var OVERLAY_STYLE = [
    "position:fixed",
    "inset:0",
    "z-index:2147483000",
    "display:flex",
    "align-items:center",
    "justify-content:center",
    "background:rgba(35,33,29,.55)",
    "padding:16px",
  ].join(";");
  var PANEL_STYLE = [
    "position:relative",
    "background:#fffefc",
    "border-radius:18px",
    "box-shadow:0 24px 64px -24px rgba(35,33,29,.45)",
    "width:100%",
    "max-width:430px",
    "height:640px",
    "max-height:calc(100vh - 48px)",
    "overflow:hidden",
  ].join(";");
  var CLOSE_STYLE = [
    "position:absolute",
    "top:8px",
    "right:8px",
    "z-index:2",
    "width:32px",
    "height:32px",
    "border:0",
    "border-radius:999px",
    "background:rgba(255,255,255,.9)",
    "color:#23211d",
    "font-size:20px",
    "line-height:1",
    "cursor:pointer",
  ].join(";");
  var FRAME_STYLE = "width:100%;height:100%;border:0;display:block;background:#fffefc";

  function open(options) {
    options = options || {};
    var problem = problemWith(options);
    if (problem) {
      fail(options, problem);
      return { close: function () {} };
    }

    var overlay = null;
    var frame = null;
    var popup = null;
    var token = "";
    var listening = false;
    var closeTimer = null;
    var closed = false;

    function teardown() {
      if (closed) return;
      closed = true;
      if (closeTimer) clearTimeout(closeTimer);
      if (listening) window.removeEventListener("message", onMessage);
      document.removeEventListener("keydown", onKeydown);
      if (frame && frame.parentNode) frame.parentNode.removeChild(frame);
      if (overlay && overlay.parentNode) overlay.parentNode.removeChild(overlay);
      if (popup && !popup.closed) {
        try {
          popup.close();
        } catch {
          /* A browser may refuse to close a window it did not open; the buyer can. */
        }
      }
      if (typeof options.onClose === "function") options.onClose();
    }

    function onKeydown(event) {
      if (event.key === "Escape") teardown();
    }

    function onMessage(event) {
      if (event.origin !== origin) return;
      var data = event.data;
      // The token proves this message belongs to the checkout this call opened,
      // not to another one running on the same page.
      if (!data || data.type !== "paylix:checkout") return;
      if (token && data.token !== token) return;
      if (data.event !== "result") return;
      if (typeof options.onResult === "function") options.onResult(data);
      if (options.autoClose === false) return;
      var delay = typeof options.closeDelayMs === "number" ? options.closeDelayMs : CLOSE_DELAY_MS;
      closeTimer = setTimeout(teardown, delay);
    }

    function showModal(url) {
      overlay = document.createElement("div");
      overlay.id = "swippay-checkout-overlay";
      overlay.setAttribute("role", "dialog");
      overlay.setAttribute("aria-label", "SwipPay checkout");
      overlay.style.cssText = OVERLAY_STYLE;

      var panel = document.createElement("div");
      panel.style.cssText = PANEL_STYLE;

      var close = document.createElement("button");
      close.type = "button";
      close.setAttribute("aria-label", "Close the checkout");
      close.innerHTML = "&times;";
      close.style.cssText = CLOSE_STYLE;
      close.addEventListener("click", teardown);

      frame = document.createElement("iframe");
      frame.id = "swippay-checkout-frame";
      frame.src = url;
      frame.title = "SwipPay checkout";
      frame.style.cssText = FRAME_STYLE;

      panel.appendChild(close);
      panel.appendChild(frame);
      overlay.appendChild(panel);
      document.body.appendChild(overlay);
    }

    function ready(url, sessionToken) {
      token = sessionToken || tokenOf(url);
      window.addEventListener("message", onMessage);
      listening = true;
      document.addEventListener("keydown", onKeydown);

      if (options.mode === "popup") {
        popup = window.open(
          url,
          "swippay-checkout",
          "width=460,height=720,menubar=no,toolbar=no,location=no,status=no",
        );
      }
      // A blocked popup, or the default mode, falls back to the modal rather
      // than losing the sale.
      if (!popup) showModal(url);

      if (typeof options.onOpen === "function") options.onOpen({ url: url, token: token });
    }

    if (options.url) {
      ready(String(options.url), "");
    } else {
      createSession(options).then(
        function (data) {
          if (!data || !data.checkout_url || !data.token) {
            fail(options, "SwipPay did not return a checkout link");
            return;
          }
          ready(data.checkout_url, data.token);
        },
        function (error) {
          fail(options, (error && error.message) || "Could not reach SwipPay");
        },
      );
    }

    return { close: teardown };
  }

  window.SwipPayCheckout = { open: open, version: "0.4.0" };
})();
