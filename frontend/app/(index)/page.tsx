import { connection } from "next/server";
import { isAuthEnabled } from "@/utils/authEnabled";
import HomePage from "./HomePage";

export default async function Home() {
  // Render per request so AUTH_ENABLED is read at runtime, not at build time
  await connection();

  return (
    <HomePage authEnabled={isAuthEnabled()} />
  );
}
