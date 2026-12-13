"use client";

import { useCallback } from "react";
import { useLocale } from "@/components/LanguageProvider";
import type { Locale } from "./core";

/**
 * Dashboard strings live in their own namespace with an English fallback. The
 * landing page's Dict is strict — a new key breaks the build until all five
 * locales have it — which is right for the marketing copy but wrong for a
 * dashboard with hundreds of operational labels. A missing translation here falls
 * back to English instead of failing, so the shell can ship and translations can
 * follow.
 */

const en = {
  "nav.group.payments": "Payments",
  "nav.group.risk": "Risk",
  "nav.group.developers": "Developers",
  "nav.group.workspace": "Workspace",
  "nav.devices": "Devices",
  "nav.overview": "Overview",
  "nav.payments": "Payments",
  "nav.orders": "Orders",
  "nav.risk": "Risk review",
  "nav.developers": "API keys",
  "nav.webhook": "Webhook",
  "nav.team": "Team",
  "nav.settings": "Settings",
  "nav.search": "Search",
  "nav.more": "More",
  "nav.paletteHint": "Jump to a section",
  "nav.noMatches": "Nothing matches that.",
  "nav.waking": "The server is starting up. This can take up to a minute on the free plan.",
  "nav.signedInAs": "Signed in as",
  "nav.signOut": "Sign out",
  "role.owner": "Owner",
  "role.admin": "Admin",
  "role.operator": "Operator",
  "role.viewer": "Viewer",
} as const;

export type DashboardKey = keyof typeof en;

const partial: Record<Locale, Partial<Record<DashboardKey, string>>> = {
  en: {},
  bn: {
    "nav.group.payments": "পেমেন্ট",
    "nav.group.risk": "ঝুঁকি",
    "nav.group.developers": "ডেভেলপার",
    "nav.group.workspace": "ওয়ার্কস্পেস",
    "nav.devices": "ডিভাইস",
    "nav.overview": "সারসংক্ষেপ",
    "nav.payments": "পেমেন্ট",
    "nav.orders": "অর্ডার",
    "nav.risk": "ঝুঁকি পর্যালোচনা",
    "nav.developers": "API কী",
    "nav.webhook": "ওয়েবহুক",
    "nav.team": "টিম",
    "nav.settings": "সেটিংস",
    "nav.search": "খুঁজুন",
    "nav.more": "আরও",
    "nav.paletteHint": "বিভাগে যান",
    "nav.noMatches": "কিছু মেলেনি।",
    "nav.waking": "সার্ভার চালু হচ্ছে। ফ্রি প্ল্যানে এক মিনিট পর্যন্ত লাগতে পারে।",
    "nav.signedInAs": "সাইন ইন করেছেন",
    "nav.signOut": "সাইন আউট",
    "role.owner": "মালিক",
    "role.admin": "অ্যাডমিন",
    "role.operator": "অপারেটর",
    "role.viewer": "দর্শক",
  },
  hi: {
    "nav.group.payments": "भुगतान",
    "nav.group.risk": "जोखिम",
    "nav.group.developers": "डेवलपर",
    "nav.group.workspace": "वर्कस्पेस",
    "nav.devices": "डिवाइस",
    "nav.overview": "अवलोकन",
    "nav.payments": "भुगतान",
    "nav.orders": "ऑर्डर",
    "nav.risk": "जोखिम समीक्षा",
    "nav.developers": "API कुंजियाँ",
    "nav.webhook": "वेबहुक",
    "nav.team": "टीम",
    "nav.settings": "सेटिंग्स",
    "nav.search": "खोजें",
    "nav.more": "अधिक",
    "nav.paletteHint": "किसी अनुभाग पर जाएँ",
    "nav.noMatches": "कुछ भी मेल नहीं खाता।",
    "nav.waking": "सर्वर शुरू हो रहा है। मुफ़्त प्लान पर एक मिनट तक लग सकता है।",
    "nav.signedInAs": "साइन इन हैं",
    "nav.signOut": "साइन आउट",
    "role.owner": "मालिक",
    "role.admin": "एडमिन",
    "role.operator": "ऑपरेटर",
    "role.viewer": "दर्शक",
  },
  ur: {
    "nav.group.payments": "ادائیگیاں",
    "nav.group.risk": "خطرہ",
    "nav.group.developers": "ڈویلپرز",
    "nav.group.workspace": "ورک اسپیس",
    "nav.devices": "ڈیوائسز",
    "nav.overview": "جائزہ",
    "nav.payments": "ادائیگیاں",
    "nav.orders": "آرڈرز",
    "nav.risk": "خطرے کا جائزہ",
    "nav.developers": "API کیز",
    "nav.webhook": "ویب ہک",
    "nav.team": "ٹیم",
    "nav.settings": "ترتیبات",
    "nav.search": "تلاش",
    "nav.more": "مزید",
    "nav.paletteHint": "کسی حصے پر جائیں",
    "nav.noMatches": "کچھ نہیں ملا۔",
    "nav.waking": "سرور شروع ہو رہا ہے۔ مفت پلان پر ایک منٹ تک لگ سکتا ہے۔",
    "nav.signedInAs": "سائن ان ہیں",
    "nav.signOut": "سائن آؤٹ",
    "role.owner": "مالک",
    "role.admin": "ایڈمن",
    "role.operator": "آپریٹر",
    "role.viewer": "ناظر",
  },
  es: {
    "nav.group.payments": "Pagos",
    "nav.group.risk": "Riesgo",
    "nav.group.developers": "Desarrolladores",
    "nav.group.workspace": "Espacio de trabajo",
    "nav.devices": "Dispositivos",
    "nav.overview": "Resumen",
    "nav.payments": "Pagos",
    "nav.orders": "Pedidos",
    "nav.risk": "Revisión de riesgo",
    "nav.developers": "Claves de API",
    "nav.webhook": "Webhook",
    "nav.team": "Equipo",
    "nav.settings": "Ajustes",
    "nav.search": "Buscar",
    "nav.more": "Más",
    "nav.paletteHint": "Ir a una sección",
    "nav.noMatches": "No hay coincidencias.",
    "nav.waking": "El servidor se está iniciando. Puede tardar hasta un minuto en el plan gratuito.",
    "nav.signedInAs": "Sesión iniciada como",
    "nav.signOut": "Cerrar sesión",
    "role.owner": "Propietario",
    "role.admin": "Administrador",
    "role.operator": "Operador",
    "role.viewer": "Lector",
  },
};

export type DashboardTranslate = (key: DashboardKey) => string;

export function useDashboardT(): DashboardTranslate {
  const locale = useLocale();
  return useCallback(
    (key: DashboardKey) => partial[locale]?.[key] ?? en[key],
    [locale],
  );
}