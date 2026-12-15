"use client";

import type { FCWithChildren } from "@naur/shared/types";
import { SessionProvider } from "next-auth/react";

/**
 * Provides NextAuth session context to client components.
 * Wrap only the routes that need `useSession()`. Public pages stay
 * unwrapped so they don't fetch /api/auth/session on every load.
 * https://next-auth.js.org/getting-started/client#sessionprovider
 */
const AuthSessionProvider: FCWithChildren = ({ children }) => {
  return <SessionProvider>{children}</SessionProvider>;
};

export default AuthSessionProvider;
