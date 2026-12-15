import type { Locale } from "./core";

/**
 * Buyer-facing checkout copy. Unlike the landing page dictionary this one covers
 * one screen, so every locale carries every key: a missing translation is a
 * build error, not an English sentence in the middle of a Bangla receipt.
 */
const en = {
  "checkout.loading": "Opening the checkout…",
  "checkout.unavailableTitle": "Checkout unavailable",
  "checkout.language": "Language",
  "checkout.error.open": "This checkout link could not be opened. Check your connection.",
  "checkout.error.invalid": "This checkout link is not valid. Ask the merchant for a new link.",
  "checkout.error.expired": "This checkout link has expired. Ask the merchant for a new link.",
  "checkout.error.rateLimited": "Too many attempts. Wait a minute and try again.",
  "checkout.error.generic": "Something went wrong. Try again in a moment.",
  "checkout.merchantFallback": "the merchant",
  "checkout.amount.due": "Amount to pay",
  "checkout.amount.to": "to {merchant}",
  "checkout.amount.order": "Order {order}",
  "checkout.provider.legend": "Which one did you pay with?",
  "checkout.trx.label": "Transaction ID (TrxID)",
  "checkout.trx.hint": "It is in the SMS you received after paying. Every message contains its own TrxID.",
  "checkout.trx.title": "6 to 24 letters or digits",
  "checkout.submit": "Verify this payment",
  "checkout.submitting": "Checking…",
  "checkout.fineprint":
    "SwipPay matches the TrxID and the amount against the payment message the merchant received. Nothing is charged here.",
  "checkout.countdown": "Link expires in {time}",
  "checkout.expired.title": "This checkout link has expired",
  "checkout.expired.lead": "This checkout link has expired. Ask {merchant} for a new link.",
  "checkout.notice.notFound": "We have not received that payment yet. Try again in a few seconds.",
  "checkout.notice.invalid": "Check the payment method and the TrxID, then try again.",
  "checkout.notice.checkFailed": "We could not check that payment. Try again in a moment.",
  "checkout.receipt.heading": "Payment receipt",
  "checkout.receipt.paidTo": "Paid to",
  "checkout.receipt.contact": "Contact",
  "checkout.receipt.order": "Order",
  "checkout.receipt.amount": "Amount",
  "checkout.receipt.paidWith": "Paid with",
  "checkout.receipt.trx": "Transaction ID",
  "checkout.receipt.payer": "Payer",
  "checkout.receipt.status": "Status",
  "checkout.receipt.statusValue": "Verified against the provider's message",
  "checkout.receipt.verifiedAt": "Verified at",
  "checkout.receipt.note":
    "SwipPay checked this payment against the payment message received by {merchant}. Keep this receipt for your records.",
  "checkout.receipt.print": "Print / Save as PDF",
  "checkout.receipt.share": "Share receipt",
  "checkout.receipt.copied": "Receipt copied.",
  "checkout.receipt.done": "Done",
  "checkout.receipt.shareTitle": "Payment receipt from {merchant}",
  "checkout.shopLabel": "Shop",
  "checkout.receipt.shopDetails": "Shop details",
  "checkout.receipt.address": "Shop address",
  "checkout.receipt.website": "Website",
  "checkout.receipt.qrAlt": "Receipt QR code",
  "checkout.receipt.qrHint": "Scan to check the receipt details",
  "checkout.outcome.verified.heading": "Payment verified",
  "checkout.outcome.verified.detail":
    "We found the payment, the TrxID and the amount all agree, so order {order} is settled.",
  "checkout.outcome.review.heading": "Payment received — waiting for the merchant",
  "checkout.outcome.review.detail":
    "The merchant can see this payment on their dashboard and will confirm it after a quick check.",
  "checkout.outcome.mismatch.heading": "The amount does not match",
  "checkout.outcome.mismatch.detail":
    "The payment we found is not for {amount}. Ask the merchant to check the order amount.",
  "checkout.outcome.used.heading": "This TrxID was used for another order",
  "checkout.outcome.used.detail":
    "That TrxID has already settled a different order. Ask the merchant for a new checkout link.",
  "checkout.outcome.rejected.heading": "The payment message was rejected",
  "checkout.outcome.rejected.detail":
    "The payment message was not accepted, so this checkout cannot be settled. Ask the merchant for a new link.",
  "checkout.outcome.fraud.heading": "Held for a security check",
  "checkout.outcome.fraud.detail":
    "Something about this payment did not look right, so it needs a merchant review before it can be approved.",
  "checkout.outcome.closed.heading": "This checkout is closed",
  "checkout.outcome.closed.detail": "Ask the merchant for a new checkout link.",
  "checkout.footnote":
    "Payments are verified by SwipPay for the merchant. Keep your payment SMS until the merchant confirms.",
} as const;

export type CheckoutKey = keyof typeof en;

type CheckoutDict = Record<CheckoutKey, string>;

const bn: CheckoutDict = {
  "checkout.loading": "চেকআউট খোলা হচ্ছে…",
  "checkout.unavailableTitle": "চেকআউট পাওয়া যাচ্ছে না",
  "checkout.language": "ভাষা",
  "checkout.error.open": "চেকআউটের লিংকটি খোলা যায়নি। ইন্টারনেট সংযোগ দেখুন।",
  "checkout.error.invalid": "চেকআউটের লিংকটি সঠিক নয়। নতুন লিংকের জন্য বিক্রেতাকে বলুন।",
  "checkout.error.expired": "চেকআউটের মেয়াদ শেষ হয়েছে। নতুন লিংকের জন্য বিক্রেতাকে বলুন।",
  "checkout.error.rateLimited": "অনেকবার চেষ্টা হয়েছে। এক মিনিট পরে আবার চেষ্টা করুন।",
  "checkout.error.generic": "কিছু একটা সমস্যা হয়েছে। একটু পরে আবার চেষ্টা করুন।",
  "checkout.merchantFallback": "বিক্রেতা",
  "checkout.amount.due": "দিতে হবে",
  "checkout.amount.to": "{merchant}-কে",
  "checkout.amount.order": "অর্ডার {order}",
  "checkout.provider.legend": "কোনটি দিয়ে পেমেন্ট করেছেন?",
  "checkout.trx.label": "ট্রানজেকশন আইডি (TrxID)",
  "checkout.trx.hint": "পেমেন্টের পর পাওয়া SMS-এ এটি আছে। প্রতিটি মেসেজে আলাদা TrxID থাকে।",
  "checkout.trx.title": "6 থেকে 24 অক্ষর বা সংখ্যা",
  "checkout.submit": "এই পেমেন্ট যাচাই করুন",
  "checkout.submitting": "যাচাই হচ্ছে…",
  "checkout.fineprint":
    "SwipPay বিক্রেতার পাওয়া পেমেন্ট মেসেজের সাথে TrxID ও টাকার পরিমাণ মেলায়। এখানে কোনো টাকা কাটা হয় না।",
  "checkout.countdown": "লিংকের মেয়াদ শেষ হবে {time} পরে",
  "checkout.expired.title": "চেকআউটের লিংকের মেয়াদ শেষ হয়েছে",
  "checkout.expired.lead": "চেকআউটের লিংকের মেয়াদ শেষ হয়েছে। নতুন লিংকের জন্য {merchant}-কে বলুন।",
  "checkout.notice.notFound": "এই পেমেন্টটি এখনো আমাদের কাছে পৌঁছায়নি। কয়েক সেকেন্ড পরে আবার চেষ্টা করুন।",
  "checkout.notice.invalid": "পেমেন্টের ধরন ও TrxID দেখুন, তারপর আবার চেষ্টা করুন।",
  "checkout.notice.checkFailed": "পেমেন্টটি যাচাই করা যায়নি। একটু পরে আবার চেষ্টা করুন।",
  "checkout.receipt.heading": "পেমেন্টের রিসিট",
  "checkout.receipt.paidTo": "যাকে দেওয়া হয়েছে",
  "checkout.receipt.contact": "যোগাযোগ",
  "checkout.receipt.order": "অর্ডার",
  "checkout.receipt.amount": "টাকার পরিমাণ",
  "checkout.receipt.paidWith": "যেভাবে দেওয়া হয়েছে",
  "checkout.receipt.trx": "ট্রানজেকশন আইডি",
  "checkout.receipt.payer": "যিনি দিয়েছেন",
  "checkout.receipt.status": "অবস্থা",
  "checkout.receipt.statusValue": "পেমেন্ট প্রদানকারীর মেসেজের সাথে যাচাই করা হয়েছে",
  "checkout.receipt.verifiedAt": "যাচাইয়ের সময়",
  "checkout.receipt.note":
    "SwipPay এই পেমেন্টটি {merchant}-এর পাওয়া মেসেজের সাথে মিলিয়ে দেখেছে। রিসিটটি রেখে দিন।",
  "checkout.receipt.print": "প্রিন্ট / PDF হিসেবে সেভ করুন",
  "checkout.receipt.share": "রিসিট শেয়ার করুন",
  "checkout.receipt.copied": "রিসিট কপি হয়েছে।",
  "checkout.receipt.done": "সম্পন্ন",
  "checkout.receipt.shareTitle": "{merchant}-এর পেমেন্টের রিসিট",
  "checkout.shopLabel": "দোকান",
  "checkout.receipt.shopDetails": "দোকানের তথ্য",
  "checkout.receipt.address": "দোকানের ঠিকানা",
  "checkout.receipt.website": "ওয়েবসাইট",
  "checkout.receipt.qrAlt": "রিসিটের QR কোড",
  "checkout.receipt.qrHint": "রিসিটের তথ্য দেখতে স্ক্যান করুন",
  "checkout.outcome.verified.heading": "পেমেন্ট যাচাই হয়েছে",
  "checkout.outcome.verified.detail":
    "পেমেন্ট, TrxID ও টাকার পরিমাণ মিলে গেছে, তাই {order} অর্ডারটি পরিশোধিত।",
  "checkout.outcome.review.heading": "পেমেন্ট পাওয়া গেছে — বিক্রেতার অপেক্ষা",
  "checkout.outcome.review.detail":
    "বিক্রেতা তাদের ড্যাশবোর্ডে এই পেমেন্টটি দেখতে পাবেন এবং দ্রুত দেখে নিশ্চিত করবেন।",
  "checkout.outcome.mismatch.heading": "টাকার পরিমাণ মেলে না",
  "checkout.outcome.mismatch.detail":
    "যে পেমেন্ট পাওয়া গেছে সেটি {amount}-এর নয়। অর্ডারের পরিমাণ দেখতে বিক্রেতাকে বলুন।",
  "checkout.outcome.used.heading": "এই TrxID অন্য অর্ডারে ব্যবহৃত হয়েছে",
  "checkout.outcome.used.detail":
    "এই TrxID আগেই অন্য একটি অর্ডার পরিশোধ করেছে। নতুন চেকআউট লিংকের জন্য বিক্রেতাকে বলুন।",
  "checkout.outcome.rejected.heading": "পেমেন্ট মেসেজটি গ্রহণ করা হয়নি",
  "checkout.outcome.rejected.detail":
    "পেমেন্ট মেসেজটি গ্রহণ করা যায়নি, তাই এই চেকআউট পরিশোধ করা যাবে না। নতুন লিংকের জন্য বিক্রেতাকে বলুন।",
  "checkout.outcome.fraud.heading": "নিরাপত্তা যাচাইয়ের জন্য আটকে রাখা হয়েছে",
  "checkout.outcome.fraud.detail":
    "এই পেমেন্টের কিছু বিষয় সন্দেহজনক মনে হয়েছে, তাই অনুমোদনের আগে বিক্রেতার যাচাই দরকার।",
  "checkout.outcome.closed.heading": "এই চেকআউট বন্ধ",
  "checkout.outcome.closed.detail": "নতুন চেকআউট লিংকের জন্য বিক্রেতাকে বলুন।",
  "checkout.footnote":
    "SwipPay বিক্রেতার পক্ষে পেমেন্ট যাচাই করে। বিক্রেতা নিশ্চিত করার আগ পর্যন্ত পেমেন্টের SMSটি রেখে দিন।",
};

const hi: CheckoutDict = {
  "checkout.loading": "चेकआउट खुल रहा है…",
  "checkout.unavailableTitle": "चेकआउट उपलब्ध नहीं है",
  "checkout.language": "भाषा",
  "checkout.error.open": "यह चेकआउट लिंक नहीं खुल सका। अपना कनेक्शन जाँचें।",
  "checkout.error.invalid": "यह चेकआउट लिंक मान्य नहीं है। विक्रेता से नया लिंक माँगें।",
  "checkout.error.expired": "यह चेकआउट लिंक समाप्त हो गया है। विक्रेता से नया लिंक माँगें।",
  "checkout.error.rateLimited": "बहुत ज़्यादा प्रयास हुए। एक मिनट रुककर फिर कोशिश करें।",
  "checkout.error.generic": "कुछ गड़बड़ हो गई। थोड़ी देर में फिर कोशिश करें।",
  "checkout.merchantFallback": "विक्रेता",
  "checkout.amount.due": "देय राशि",
  "checkout.amount.to": "{merchant} को",
  "checkout.amount.order": "ऑर्डर {order}",
  "checkout.provider.legend": "आपने किससे भुगतान किया?",
  "checkout.trx.label": "ट्रांज़ैक्शन आईडी (TrxID)",
  "checkout.trx.hint": "यह भुगतान के बाद मिले SMS में होती है। हर संदेश में अपनी अलग TrxID होती है।",
  "checkout.trx.title": "6 से 24 अक्षर या अंक",
  "checkout.submit": "यह भुगतान जाँचें",
  "checkout.submitting": "जाँच हो रही है…",
  "checkout.fineprint":
    "SwipPay विक्रेता को मिले भुगतान संदेश से TrxID और राशि मिलाता है। यहाँ कोई पैसा नहीं कटता।",
  "checkout.countdown": "लिंक {time} में समाप्त होगा",
  "checkout.expired.title": "यह चेकआउट लिंक समाप्त हो गया है",
  "checkout.expired.lead": "यह चेकआउट लिंक समाप्त हो गया है। {merchant} से नया लिंक माँगें।",
  "checkout.notice.notFound": "हमें अभी वह भुगतान नहीं मिला है। कुछ सेकंड बाद फिर कोशिश करें।",
  "checkout.notice.invalid": "भुगतान का तरीका और TrxID जाँचें, फिर कोशिश करें।",
  "checkout.notice.checkFailed": "हम वह भुगतान जाँच नहीं सके। थोड़ी देर में फिर कोशिश करें।",
  "checkout.receipt.heading": "भुगतान रसीद",
  "checkout.receipt.paidTo": "भुगतान प्राप्तकर्ता",
  "checkout.receipt.contact": "संपर्क",
  "checkout.receipt.order": "ऑर्डर",
  "checkout.receipt.amount": "राशि",
  "checkout.receipt.paidWith": "भुगतान का माध्यम",
  "checkout.receipt.trx": "ट्रांज़ैक्शन आईडी",
  "checkout.receipt.payer": "भुगतानकर्ता",
  "checkout.receipt.status": "स्थिति",
  "checkout.receipt.statusValue": "प्रदाता के संदेश से सत्यापित",
  "checkout.receipt.verifiedAt": "सत्यापन समय",
  "checkout.receipt.note":
    "SwipPay ने इस भुगतान को {merchant} को मिले भुगतान संदेश से जाँचा है। यह रसीद संभालकर रखें।",
  "checkout.receipt.print": "प्रिंट / PDF के रूप में सेव करें",
  "checkout.receipt.share": "रसीद शेयर करें",
  "checkout.receipt.copied": "रसीद कॉपी हो गई।",
  "checkout.receipt.done": "हो गया",
  "checkout.receipt.shareTitle": "{merchant} की भुगतान रसीद",
  "checkout.shopLabel": "दुकान",
  "checkout.receipt.shopDetails": "दुकान की जानकारी",
  "checkout.receipt.address": "दुकान का पता",
  "checkout.receipt.website": "वेबसाइट",
  "checkout.receipt.qrAlt": "रसीद का QR कोड",
  "checkout.receipt.qrHint": "रसीद की जानकारी देखने के लिए स्कैन करें",
  "checkout.outcome.verified.heading": "भुगतान सत्यापित",
  "checkout.outcome.verified.detail":
    "भुगतान, TrxID और राशि तीनों मेल खाते हैं, इसलिए ऑर्डर {order} भुगतान हो गया है।",
  "checkout.outcome.review.heading": "भुगतान मिला — विक्रेता की प्रतीक्षा",
  "checkout.outcome.review.detail":
    "विक्रेता इस भुगतान को अपने डैशबोर्ड पर देख सकते हैं और जल्दी जाँच के बाद पुष्टि करेंगे।",
  "checkout.outcome.mismatch.heading": "राशि मेल नहीं खाती",
  "checkout.outcome.mismatch.detail":
    "जो भुगतान मिला वह {amount} का नहीं है। विक्रेता से ऑर्डर की राशि जाँचने को कहें।",
  "checkout.outcome.used.heading": "यह TrxID किसी और ऑर्डर में इस्तेमाल हुआ",
  "checkout.outcome.used.detail":
    "यह TrxID पहले ही किसी दूसरे ऑर्डर का भुगतान कर चुका है। विक्रेता से नया चेकआउट लिंक माँगें।",
  "checkout.outcome.rejected.heading": "भुगतान संदेश अस्वीकार हुआ",
  "checkout.outcome.rejected.detail":
    "भुगतान संदेश स्वीकार नहीं हुआ, इसलिए यह चेकआउट पूरा नहीं हो सकता। विक्रेता से नया लिंक माँगें।",
  "checkout.outcome.fraud.heading": "सुरक्षा जाँच के लिए रोका गया",
  "checkout.outcome.fraud.detail":
    "इस भुगतान में कुछ संदेहजनक लगा, इसलिए मंज़ूरी से पहले विक्रेता की जाँच ज़रूरी है।",
  "checkout.outcome.closed.heading": "यह चेकआउट बंद है",
  "checkout.outcome.closed.detail": "विक्रेता से नया चेकआउट लिंक माँगें।",
  "checkout.footnote":
    "SwipPay विक्रेता की ओर से भुगतान जाँचता है। विक्रेता के पुष्टि करने तक भुगतान का SMS रखें।",
};

const ur: CheckoutDict = {
  "checkout.loading": "چیک آؤٹ کھل رہا ہے…",
  "checkout.unavailableTitle": "چیک آؤٹ دستیاب نہیں",
  "checkout.language": "زبان",
  "checkout.error.open": "یہ چیک آؤٹ لنک نہیں کھل سکا۔ اپنا انٹرنیٹ کنکشن دیکھیں۔",
  "checkout.error.invalid": "یہ چیک آؤٹ لنک درست نہیں ہے۔ نئے لنک کے لیے فروخت کنندہ سے کہیں۔",
  "checkout.error.expired": "اس چیک آؤٹ لنک کی مدت ختم ہو گئی ہے۔ نئے لنک کے لیے فروخت کنندہ سے کہیں۔",
  "checkout.error.rateLimited": "بہت زیادہ کوششیں ہوئیں۔ ایک منٹ رک کر دوبارہ کوشش کریں۔",
  "checkout.error.generic": "کچھ غلط ہو گیا۔ تھوڑی دیر بعد دوبارہ کوشش کریں۔",
  "checkout.merchantFallback": "فروخت کنندہ",
  "checkout.amount.due": "واجب الادا رقم",
  "checkout.amount.to": "{merchant} کو",
  "checkout.amount.order": "آرڈر {order}",
  "checkout.provider.legend": "آپ نے کس سے ادائیگی کی؟",
  "checkout.trx.label": "ٹرانزیکشن آئی ڈی (TrxID)",
  "checkout.trx.hint": "یہ ادائیگی کے بعد آنے والے SMS میں ہوتی ہے۔ ہر پیغام کی اپنی الگ TrxID ہوتی ہے۔",
  "checkout.trx.title": "6 سے 24 حروف یا ہندسے",
  "checkout.submit": "یہ ادائیگی جانچیں",
  "checkout.submitting": "جانچا جا رہا ہے…",
  "checkout.fineprint":
    "SwipPay فروخت کنندہ کو ملے ادائیگی کے پیغام سے TrxID اور رقم ملاتا ہے۔ یہاں کوئی رقم نہیں کٹتی۔",
  "checkout.countdown": "لنک {time} میں ختم ہو جائے گا",
  "checkout.expired.title": "اس چیک آؤٹ لنک کی مدت ختم ہو گئی ہے",
  "checkout.expired.lead": "اس چیک آؤٹ لنک کی مدت ختم ہو گئی ہے۔ نئے لنک کے لیے {merchant} سے کہیں۔",
  "checkout.notice.notFound": "ہمیں ابھی وہ ادائیگی نہیں ملی۔ چند سیکنڈ بعد دوبارہ کوشش کریں۔",
  "checkout.notice.invalid": "ادائیگی کا طریقہ اور TrxID دیکھیں، پھر دوبارہ کوشش کریں۔",
  "checkout.notice.checkFailed": "ہم وہ ادائیگی نہیں جانچ سکے۔ تھوڑی دیر بعد دوبارہ کوشش کریں۔",
  "checkout.receipt.heading": "ادائیگی کی رسید",
  "checkout.receipt.paidTo": "وصول کنندہ",
  "checkout.receipt.contact": "رابطہ",
  "checkout.receipt.order": "آرڈر",
  "checkout.receipt.amount": "رقم",
  "checkout.receipt.paidWith": "ادائیگی کا ذریعہ",
  "checkout.receipt.trx": "ٹرانزیکشن آئی ڈی",
  "checkout.receipt.payer": "ادا کرنے والا",
  "checkout.receipt.status": "حالت",
  "checkout.receipt.statusValue": "فراہم کنندہ کے پیغام سے تصدیق شدہ",
  "checkout.receipt.verifiedAt": "تصدیق کا وقت",
  "checkout.receipt.note":
    "SwipPay نے یہ ادائیگی {merchant} کو ملے پیغام سے جانچی ہے۔ یہ رسید محفوظ رکھیں۔",
  "checkout.receipt.print": "پرنٹ / PDF کے طور پر محفوظ کریں",
  "checkout.receipt.share": "رسید شیئر کریں",
  "checkout.receipt.copied": "رسید کاپی ہو گئی۔",
  "checkout.receipt.done": "ہو گیا",
  "checkout.receipt.shareTitle": "{merchant} کی ادائیگی کی رسید",
  "checkout.shopLabel": "دکان",
  "checkout.receipt.shopDetails": "دکان کی تفصیل",
  "checkout.receipt.address": "دکان کا پتہ",
  "checkout.receipt.website": "ویب سائٹ",
  "checkout.receipt.qrAlt": "رسید کا QR کوڈ",
  "checkout.receipt.qrHint": "رسید کی تفصیل دیکھنے کے لیے اسکین کریں",
  "checkout.outcome.verified.heading": "ادائیگی کی تصدیق ہو گئی",
  "checkout.outcome.verified.detail":
    "ادائیگی، TrxID اور رقم تینوں میل کھاتے ہیں، اس لیے آرڈر {order} ادا شدہ ہے۔",
  "checkout.outcome.review.heading": "ادائیگی مل گئی — فروخت کنندہ کا انتظار",
  "checkout.outcome.review.detail":
    "فروخت کنندہ یہ ادائیگی اپنے ڈیش بورڈ پر دیکھ سکتا ہے اور فوری جانچ کے بعد تصدیق کرے گا۔",
  "checkout.outcome.mismatch.heading": "رقم میل نہیں کھاتی",
  "checkout.outcome.mismatch.detail":
    "جو ادائیگی ملی وہ {amount} کی نہیں ہے۔ فروخت کنندہ سے آرڈر کی رقم جانچنے کو کہیں۔",
  "checkout.outcome.used.heading": "یہ TrxID کسی اور آرڈر میں استعمال ہوا",
  "checkout.outcome.used.detail":
    "یہ TrxID پہلے ہی کسی دوسرے آرڈر کی ادائیگی کر چکا ہے۔ نئے چیک آؤٹ لنک کے لیے فروخت کنندہ سے کہیں۔",
  "checkout.outcome.rejected.heading": "ادائیگی کا پیغام مسترد ہو گیا",
  "checkout.outcome.rejected.detail":
    "ادائیگی کا پیغام قبول نہیں ہوا، اس لیے یہ چیک آؤٹ مکمل نہیں ہو سکتا۔ نئے لنک کے لیے فروخت کنندہ سے کہیں۔",
  "checkout.outcome.fraud.heading": "حفاظتی جانچ کے لیے روکا گیا",
  "checkout.outcome.fraud.detail":
    "اس ادائیگی میں کچھ مشکوک لگا، اس لیے منظوری سے پہلے فروخت کنندہ کی جانچ ضروری ہے۔",
  "checkout.outcome.closed.heading": "یہ چیک آؤٹ بند ہے",
  "checkout.outcome.closed.detail": "نئے چیک آؤٹ لنک کے لیے فروخت کنندہ سے کہیں۔",
  "checkout.footnote":
    "SwipPay فروخت کنندہ کی طرف سے ادائیگی کی تصدیق کرتا ہے۔ فروخت کنندہ کی تصدیق تک ادائیگی کا SMS رکھیں۔",
};

const es: CheckoutDict = {
  "checkout.loading": "Abriendo el pago…",
  "checkout.unavailableTitle": "Pago no disponible",
  "checkout.language": "Idioma",
  "checkout.error.open": "No se pudo abrir este enlace de pago. Revisa tu conexión.",
  "checkout.error.invalid": "Este enlace de pago no es válido. Pide uno nuevo al vendedor.",
  "checkout.error.expired": "Este enlace de pago ha caducado. Pide uno nuevo al vendedor.",
  "checkout.error.rateLimited": "Demasiados intentos. Espera un minuto y vuelve a intentarlo.",
  "checkout.error.generic": "Algo salió mal. Inténtalo de nuevo en un momento.",
  "checkout.merchantFallback": "el vendedor",
  "checkout.amount.due": "Importe a pagar",
  "checkout.amount.to": "a {merchant}",
  "checkout.amount.order": "Pedido {order}",
  "checkout.provider.legend": "¿Con cuál pagaste?",
  "checkout.trx.label": "ID de transacción (TrxID)",
  "checkout.trx.hint": "Está en el SMS que recibiste después de pagar. Cada mensaje tiene su propio TrxID.",
  "checkout.trx.title": "6 a 24 letras o números",
  "checkout.submit": "Verificar este pago",
  "checkout.submitting": "Comprobando…",
  "checkout.fineprint":
    "SwipPay compara el TrxID y el importe con el mensaje de pago que recibió el vendedor. Aquí no se cobra nada.",
  "checkout.countdown": "El enlace caduca en {time}",
  "checkout.expired.title": "Este enlace de pago ha caducado",
  "checkout.expired.lead": "Este enlace de pago ha caducado. Pide uno nuevo a {merchant}.",
  "checkout.notice.notFound": "Todavía no hemos recibido ese pago. Vuelve a intentarlo en unos segundos.",
  "checkout.notice.invalid": "Revisa el método de pago y el TrxID y vuelve a intentarlo.",
  "checkout.notice.checkFailed": "No pudimos comprobar ese pago. Inténtalo de nuevo en un momento.",
  "checkout.receipt.heading": "Recibo de pago",
  "checkout.receipt.paidTo": "Pagado a",
  "checkout.receipt.contact": "Contacto",
  "checkout.receipt.order": "Pedido",
  "checkout.receipt.amount": "Importe",
  "checkout.receipt.paidWith": "Pagado con",
  "checkout.receipt.trx": "ID de transacción",
  "checkout.receipt.payer": "Pagador",
  "checkout.receipt.status": "Estado",
  "checkout.receipt.statusValue": "Verificado con el mensaje del proveedor",
  "checkout.receipt.verifiedAt": "Verificado el",
  "checkout.receipt.note":
    "SwipPay comprobó este pago con el mensaje de pago recibido por {merchant}. Conserva este recibo.",
  "checkout.receipt.print": "Imprimir / Guardar como PDF",
  "checkout.receipt.share": "Compartir recibo",
  "checkout.receipt.copied": "Recibo copiado.",
  "checkout.receipt.done": "Listo",
  "checkout.receipt.shareTitle": "Recibo de pago de {merchant}",
  "checkout.shopLabel": "Tienda",
  "checkout.receipt.shopDetails": "Datos de la tienda",
  "checkout.receipt.address": "Dirección de la tienda",
  "checkout.receipt.website": "Sitio web",
  "checkout.receipt.qrAlt": "Código QR del recibo",
  "checkout.receipt.qrHint": "Escanea para ver los datos del recibo",
  "checkout.outcome.verified.heading": "Pago verificado",
  "checkout.outcome.verified.detail":
    "El pago, el TrxID y el importe coinciden, así que el pedido {order} está pagado.",
  "checkout.outcome.review.heading": "Pago recibido — esperando al vendedor",
  "checkout.outcome.review.detail":
    "El vendedor puede ver este pago en su panel y lo confirmará tras una revisión rápida.",
  "checkout.outcome.mismatch.heading": "El importe no coincide",
  "checkout.outcome.mismatch.detail":
    "El pago que encontramos no es de {amount}. Pide al vendedor que revise el importe del pedido.",
  "checkout.outcome.used.heading": "Este TrxID se usó en otro pedido",
  "checkout.outcome.used.detail":
    "Ese TrxID ya pagó otro pedido. Pide al vendedor un nuevo enlace de pago.",
  "checkout.outcome.rejected.heading": "Se rechazó el mensaje de pago",
  "checkout.outcome.rejected.detail":
    "No se aceptó el mensaje de pago, así que este pago no se puede completar. Pide al vendedor un nuevo enlace.",
  "checkout.outcome.fraud.heading": "Retenido por control de seguridad",
  "checkout.outcome.fraud.detail":
    "Algo de este pago no parecía correcto, así que necesita una revisión del vendedor antes de aprobarse.",
  "checkout.outcome.closed.heading": "Este pago está cerrado",
  "checkout.outcome.closed.detail": "Pide al vendedor un nuevo enlace de pago.",
  "checkout.footnote":
    "SwipPay verifica los pagos en nombre del vendedor. Conserva el SMS de pago hasta que el vendedor confirme.",
};

const dictionaries: Record<Locale, CheckoutDict> = { en, bn, hi, ur, es };

export type CheckoutTranslate = (key: CheckoutKey, vars?: Record<string, string | number>) => string;

export function makeCheckoutT(locale: Locale): CheckoutTranslate {
  const dict = dictionaries[locale] ?? en;
  return (key, vars) => {
    let text = dict[key] ?? en[key];
    if (vars) {
      for (const [name, value] of Object.entries(vars)) {
        text = text.replaceAll(`{${name}}`, String(value));
      }
    }
    return text;
  };
}
