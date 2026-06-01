"use client";

import { useActionState } from "react";
import { loginAction } from "@/app/actions/auth";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useErrorToast } from "@/hooks/use-error-toast";

export default function LoginPage() {
  const [state, action, pending] = useActionState(loginAction, { email: "" });
  useErrorToast(state.general ?? state.fields?.email ?? state.fields?.password);

  return (
    <div className="page-enter flex min-h-screen items-center justify-center bg-background px-4">
      <div className="w-full max-w-sm space-y-8">
        <div>
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Secure</p>
          <h1 className="mt-3 text-2xl font-semibold tracking-tight text-foreground">Sign in</h1>
        </div>

        <form action={action} className="space-y-5">
          <div className="space-y-1.5">
            <Label htmlFor="email" className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              Email
            </Label>
            <Input
              key={state.email}
              id="email"
              name="email"
              type="email"
              autoComplete="email"
              defaultValue={state.email}
              aria-describedby={state.fields?.email ? "email-error" : undefined}
            />
            {state.fields?.email && (
              <p id="email-error" className="text-sm text-destructive">
                {state.fields.email}
              </p>
            )}
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="password" className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              Password
            </Label>
            <Input
              id="password"
              name="password"
              type="password"
              autoComplete="current-password"
              aria-describedby={state.fields?.password ? "password-error" : undefined}
            />
            {state.fields?.password && (
              <p id="password-error" className="text-sm text-destructive">
                {state.fields.password}
              </p>
            )}
          </div>

          {state.general && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.general}</p>}

          <Button type="submit" className="w-full" disabled={pending}>
            {pending ? "Signing in…" : "Sign in"}
          </Button>
        </form>
      </div>
    </div>
  );
}
