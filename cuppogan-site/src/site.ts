/** Contact data published in the Terms and the Privacy Policy (v1.0). */
export const contact = {
  email: "atencion@cuppogan.com",
  whatsappDisplay: "+1 (201) 350-6141",
  whatsappNumber: "12013506141",
  address: "Calle 37 No. 14-31, Bogotá D.C.",
};

/**
 * The A/B test of the landing page. Each variant is served at /<key> (/a, /b)
 * with noindex, and the ads send their traffic there: Meta's A/B test or a
 * Google Ads experiment splits it, one ad set or arm per URL. The home page
 * (/) stays the control without a tag, for organic visits.
 *
 * A variant tags what it can measure: the WhatsApp message ends in "(A)" or
 * "(B)", so the advisor knows where each rancher came from and activations
 * can be compared, and the ad events (Contact, generate_lead, video) carry
 * `variant`. Change one thing per test; to start a new one, rename it and
 * edit the variants' options.
 */
export const experiment = {
  name: "ejemplo-vs-video",
  variants: {
    a: { label: "Control: el video bajo el hero", exampleFirst: false },
    b: { label: "El ejemplo de compra bajo el hero, antes del video", exampleFirst: true },
  },
} as const;
export type VariantKey = keyof typeof experiment.variants;

const greeting = "Hola, quiero activar mi beneficio CuppoGan";

/** The WhatsApp link; on a variant, the message carries its code. */
export const whatsappLink = (variant?: VariantKey) => {
  const text = variant ? `${greeting} (${variant.toUpperCase()})` : greeting;
  return `https://wa.me/${contact.whatsappNumber}?text=${encodeURIComponent(text)}`;
};

/**
 * Brand tokens: the cuppogan.com wordmark (yellow + lime on deep green) inside
 * the TVGAN family look (grass green, sun yellow, cream, earth brown).
 */
export const brand = {
  deepGreen: "#06673D",
  grassGreen: "#539021",
  sunYellow: "#FFC700",
  lime: "#74C92E",
  earth: "#3D1512",
  ink: "#22201C",
  cream: "#F7F5EF",
};

/**
 * Ad tracking for the Meta and Google Ads campaigns. The IDs are public by
 * design (they ship in the page). Leave a value empty and its tag is not
 * loaded at all.
 *
 * - metaPixelId: the Meta (Facebook/Instagram) Pixel ID, digits only.
 * - googleTagIds: Google tag IDs, e.g. a GA4 "G-XXXX" and/or Google Ads "AW-XXXX".
 * - googleAdsLeadConversion: the Ads conversion action, "AW-XXXX/label", sent
 *   when someone taps a WhatsApp button (the site's only conversion).
 */
export const tracking = {
  metaPixelId: "",
  // The Google tag of CuppoGan's Google Ads account (TechX), the one Google
  // Ads hands out as container GTM-T8PTT7FL: that container only holds this
  // destination.
  googleTagIds: ["AW-18617987402"] as string[],
  // The "Contact" conversion action (Goals > Conversions in Google Ads).
  googleAdsLeadConversion: "AW-18617987402/cuBZCIW9vMYdEMri361F",
};
