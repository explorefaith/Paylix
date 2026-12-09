export function formatBDT(paisa: number) {
  return new Intl.NumberFormat("en-BD", {
    style: "currency",
    currency: "BDT",
    minimumFractionDigits: 2,
  }).format(paisa / 100);
}

export function formatDate(value: string | null) {
  if (!value) return "Never";
  return new Intl.DateTimeFormat("en-GB", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

export function providerName(provider: "bkash" | "nagad") {
  return provider === "bkash" ? "bKash" : "Nagad";
}
