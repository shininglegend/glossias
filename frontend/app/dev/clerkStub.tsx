/**
 * Stand-in for `~/lib/clerk` when the dev bypass is on
 * (`npm run dev:bypass`, see vite.config.ts). It reports a signed-in user and
 * sends no token; the dev proxy adds the `dev_auth` header, which the backend
 * accepts only when it runs with DEV_USER. Never part of a production build:
 * vite.config.ts aliases `~/lib/clerk` to it only for `vite serve`.
 */
import type { ReactNode } from "react";

if (!import.meta.env.DEV) {
  throw new Error("The Clerk dev stub must not be used outside dev.");
}

const DEV_USER = {
  id: "dev-bypass-user",
  fullName: "Dev User",
  firstName: "Dev",
};

export function ClerkProvider({ children }: { children: ReactNode }) {
  return <>{children}</>;
}

// Module-level so every render sees the same identities, as real Clerk's
// `getToken` is stable. A fresh function per render changes
// `useAuthenticatedFetch` and every API hook built on it, and effects that
// depend on those refetch on every render.
const AUTH = {
  isLoaded: true,
  isSignedIn: true,
  userId: DEV_USER.id,
  getToken: async () => null as string | null,
};
const USER = { isLoaded: true, isSignedIn: true, user: DEV_USER };

export function useAuth() {
  return AUTH;
}

export function useUser() {
  return USER;
}

export function Show({
  when,
  children,
}: {
  when: "signed-in" | "signed-out";
  children: ReactNode;
}) {
  return when === "signed-in" ? <>{children}</> : null;
}

export function UserButton() {
  return (
    <span
      className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-amber-500 text-xs font-bold text-white"
      title="Dev bypass: signed in without Clerk"
    >
      DEV
    </span>
  );
}

export function SignInButton({ children }: { children?: ReactNode }) {
  return <>{children}</>;
}

export function SignUpButton({ children }: { children?: ReactNode }) {
  return <>{children}</>;
}
