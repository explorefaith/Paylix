"use client";


export default function GlobalErrorPage({
  error,
  retry,
  reset,
}: {
  error: unknown;
  retry?: () => void;
  reset?: () => void;
}) {
  const recover = retry ?? reset;
  const digest =
    error !== null && typeof error === "object" && "digest" in error
      ? String((error as { digest?: string }).digest ?? "")
      : "";

  return (
    <html lang="en">
      <body
        style={{
          margin: 0,
          minHeight: "100vh",
          display: "grid",
          placeItems: "center",
          padding: "32px 20px",
          background: "#faf8f5",
          color: "#23211d",
          fontFamily: "system-ui, -apple-system, sans-serif",
          lineHeight: 1.6,
        }}
      >
        <title>Something went wrong — SwipPay</title>
        <main
          style={{
            width: "100%",
            maxWidth: "520px",
            padding: "36px 32px",
            border: "1px solid #e8e3db",
            borderRadius: "24px",
            background: "#fffefc",
            boxShadow: "0 20px 48px -30px rgba(58, 48, 36, 0.28)",
          }}
        >
          <p style={{ margin: 0, color: "#8a5c33", fontWeight: 600, letterSpacing: "0.02em" }}>SwipPay</p>
          <p
            style={{
              margin: "10px 0 0",
              fontSize: "0.75rem",
              letterSpacing: "0.14em",
              textTransform: "uppercase",
              color: "#6b6459",
            }}
          >
            Something went wrong
          </p>
          <h1
            style={{
              margin: "6px 0 12px",
              fontFamily: "Georgia, 'Times New Roman', serif",
              fontWeight: 500,
              fontSize: "1.75rem",
              lineHeight: 1.15,
              letterSpacing: "-0.02em",
            }}
          >
            The site could not start this page.
          </h1>
          <p style={{ margin: "0 0 8px", color: "#6b6459" }}>
            This is almost always temporary. Try again; nothing was charged and no payment was lost.
          </p>
          {digest ? (
            <p style={{ margin: "0 0 8px", fontSize: "0.8rem", color: "#6b6459" }}>
              Reference: <code style={{ fontFamily: "ui-monospace, monospace" }}>{digest}</code>
            </p>
          ) : null}
          <div style={{ display: "flex", gap: "10px", flexWrap: "wrap", marginTop: "18px" }}>
            {recover ? (
              <button
                type="button"
                onClick={() => recover()}
                style={{
                  padding: "13px 24px",
                  border: "1px solid #23211d",
                  borderRadius: "999px",
                  background: "#23211d",
                  color: "#faf8f5",
                  font: "inherit",
                  cursor: "pointer",
                }}
              >
                Try again
              </button>
            ) : null}
            {}
            {}
            <a
              href="/"
              style={{
                padding: "13px 24px",
                border: "1px solid #23211d",
                borderRadius: "999px",
                color: "#23211d",
                textDecoration: "none",
              }}
            >
              Back to the front page
            </a>
          </div>
        </main>
      </body>
    </html>
  );
}