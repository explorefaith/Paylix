import { cookies } from "next/headers";

import {
  COUNTRY_COOKIE,
  LANG_COOKIE,
  getDictionary,
  isLocale,
  localeFromCountry,
  makeTranslate,
  type Locale,
  type Translate,
} from "./core";

export async function getServerLocale(): Promise<Locale> {
  const store = await cookies();
  const chosen = store.get(LANG_COOKIE)?.value;
  if (isLocale(chosen)) return chosen;
  return localeFromCountry(store.get(COUNTRY_COOKIE)?.value);
}

export async function getServerT(): Promise<Translate> {
  const locale = await getServerLocale();
  return makeTranslate(getDictionary(locale));
}
