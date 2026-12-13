/**
 * Whether accounts (sign in, sign up, password reset) are available.
 * Read on the server at runtime from AUTH_ENABLED. Enabled unless set to "false" or "0".
 * Not NEXT_PUBLIC_, so it is not baked into the build and is undefined in the browser:
 * pass the result to client components as a prop.
 */
export function isAuthEnabled(): boolean {
  const value = process.env.AUTH_ENABLED?.toLowerCase();
  return value !== 'false' && value !== '0';
}
