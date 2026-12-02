/** Contact data published in the Terms and the Privacy Policy (v1.0). */
export const contact = {
  email: "atencion@cuppogan.com",
  whatsappDisplay: "+1 (201) 350-6141",
  whatsappNumber: "12013506141",
  address: "Calle 37 No. 14-31, Bogotá D.C.",
};

export const whatsappLink = (text = "Hola, quiero activar mi beneficio CuppoGan") =>
  `https://wa.me/${contact.whatsappNumber}?text=${encodeURIComponent(text)}`;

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
  googleTagIds: [] as string[],
  googleAdsLeadConversion: "",
};
