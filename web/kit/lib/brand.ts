// The owner app shell supplies these values from the service configuration.
const page = typeof document === "undefined" ? undefined : document.documentElement.dataset;
export const brandName = page?.brand || "";
export const brandSlug = page?.brandSlug || "";
export const supportURL = page?.support || "/support";
export const assetRoot = page?.assets || "";
export const installPath = page?.install || "";
export const docsPath = page?.docs || "";
