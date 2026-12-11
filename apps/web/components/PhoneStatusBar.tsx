import type { Locale } from "@/lib/i18n/core";
import { formatPhoneDate, formatPhoneTime } from "@/lib/phoneTime";
import { LivePhoneDate, LivePhoneTime } from "@/components/PhoneNow";


function SignalIcon() {
  return (
    <svg viewBox="0 0 18 12" aria-hidden="true" focusable="false">
      <rect x="0" y="7.5" width="3" height="4.5" rx="1" fill="currentColor" />
      <rect x="5" y="5" width="3" height="7" rx="1" fill="currentColor" />
      <rect x="10" y="2.5" width="3" height="9.5" rx="1" fill="currentColor" />
      <rect x="15" y="0" width="3" height="12" rx="1" fill="currentColor" opacity="0.35" />
    </svg>
  );
}

function WifiIcon() {
  return (
    <svg viewBox="0 0 16 12" aria-hidden="true" focusable="false">
      <path
        d="M1.5 3.8a10.5 10.5 0 0 1 13 0M4 6.8a6.8 6.8 0 0 1 8 0"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
      />
      <circle cx="8" cy="10" r="1.15" fill="currentColor" />
    </svg>
  );
}

function BatteryIcon() {
  return (
    <svg viewBox="0 0 27 12" aria-hidden="true" focusable="false">
      <rect x="0.6" y="0.6" width="21.8" height="10.8" rx="3.4" fill="none" stroke="currentColor" strokeOpacity="0.45" strokeWidth="1.1" />
      <rect x="2.1" y="2.1" width="15" height="7.8" rx="2" fill="currentColor" />
      <path d="M24.4 4v4c1-.1 1.7-.9 1.7-2s-.7-1.9-1.7-2z" fill="currentColor" opacity="0.5" />
    </svg>
  );
}

function CalendarIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <rect x="2" y="3" width="12" height="11.5" rx="2.5" fill="none" stroke="currentColor" strokeWidth="1.3" />
      <path d="M2 7h12M5.2 1.8V4M10.8 1.8V4" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
    </svg>
  );
}

export function PhoneStatusBar({ locale }: { locale: Locale }) {
  const now = new Date();
  const time = formatPhoneTime(now, locale);
  const date = formatPhoneDate(now, locale);

  return (
    <>
      <div className="phone-status" aria-hidden="true">
        <LivePhoneTime locale={locale} initialText={time} />
        <span className="phone-island">
          <span className="phone-camera" />
        </span>
        <span className="phone-status-icons">
          <SignalIcon />
          <WifiIcon />
          <BatteryIcon />
        </span>
      </div>
      <p className="phone-date" aria-hidden="true">
        <CalendarIcon />
        <LivePhoneDate locale={locale} initialText={date} />
      </p>
    </>
  );
}
