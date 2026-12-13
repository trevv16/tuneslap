// Token management functions
const TOKEN_KEY = "tuneslap_api_token";

export function getStoredToken(): string | null {
  if (typeof window === "undefined") return null;
  // Accounts off (set by the root layout): ignore leftover tokens so nothing calls the API
  if (document.documentElement.dataset.accounts === "off") return null;
  return localStorage.getItem(TOKEN_KEY);
}

export function setStoredToken(token: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(TOKEN_KEY, token);
}

export function removeStoredToken(): void {
  if (typeof window === "undefined") return;
  localStorage.removeItem(TOKEN_KEY);
}
