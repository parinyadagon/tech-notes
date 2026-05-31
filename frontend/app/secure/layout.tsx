import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { SiteShell } from "@/components/site-shell";
import { getMe, ApiError } from "@/lib/api.server";
import { SecureNav } from "./_components/secure-nav";

export const metadata: Metadata = {
  title: "Secure",
  description: "Secure publishing tools for managing Tech Notes content.",
  robots: { index: false, follow: false },
};

export default async function SecureLayout({ children }: { children: React.ReactNode }) {
  let user;
  try {
    user = await getMe();
  } catch (err) {
    if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
      redirect("/login");
    }
    redirect("/login");
  }

  return (
    <SiteShell>
      <div className="mx-auto w-full max-w-3xl px-4 pt-8 sm:px-6 sm:pt-14 lg:pt-16">
        <SecureNav user={user} />
        <div className="py-6 sm:py-8">{children}</div>
      </div>
    </SiteShell>
  );
}
