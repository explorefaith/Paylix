// SwipPay for WooCommerce: open the hosted checkout and poll until verified.
(function () {
  "use strict";

  function post(ajaxUrl, fields) {
    var body = new URLSearchParams(fields);
    return fetch(ajaxUrl, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/x-www-form-urlencoded; charset=UTF-8" },
      body: body.toString(),
    }).then(function (response) {
      return response.json();
    });
  }

  document.addEventListener("click", function (event) {
    var button = event.target.closest(".swippay-checkout-button");
    if (!button) {
      return;
    }
    var box = button.closest(".swippay-checkout");
    if (!box || button.disabled) {
      return;
    }
    var message = box.querySelector(".swippay-checkout-message");
    var orderId = box.getAttribute("data-order");
    var nonce = box.getAttribute("data-nonce");
    var ajaxUrl = box.getAttribute("data-ajax");
    button.disabled = true;
    if (message) {
      message.textContent = "Opening SwipPay...";
    }
    post(ajaxUrl, { action: "swippay_create_session", order_id: orderId, nonce: nonce })
      .then(function (result) {
        if (!result || !result.success || !result.data || !result.data.url) {
          throw new Error((result && result.data && result.data.message) || "Could not open SwipPay.");
        }
        window.open(result.data.url, "_blank", "noopener");
        if (message) {
          message.textContent = "Complete the payment in the SwipPay window. This page checks the result automatically.";
        }
        var attempts = 0;
        var timer = window.setInterval(function () {
          attempts += 1;
          if (attempts > 150) {
            window.clearInterval(timer);
            button.disabled = false;
            if (message) {
              message.textContent = "The SwipPay window is still open. Reload this page after you finish.";
            }
            return;
          }
          post(ajaxUrl, { action: "swippay_check_session", order_id: orderId, nonce: nonce })
            .then(function (check) {
              if (!check || !check.success || !check.data) {
                return;
              }
              if (message) {
                message.textContent = check.data.message || "";
              }
              if (check.data.state === "VERIFIED") {
                window.clearInterval(timer);
                window.location.reload();
              } else if (check.data.state === "FAILED" || check.data.state === "REVIEW" || check.data.state === "EXPIRED") {
                window.clearInterval(timer);
                button.disabled = false;
              }
            })
            .catch(function () {
              // A transient network error: try again on the next tick.
            });
        }, 4000);
      })
      .catch(function (error) {
        button.disabled = false;
        if (message) {
          message.textContent = error.message || "Could not open SwipPay.";
        }
      });
  });
})();
