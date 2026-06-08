"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { createUserAction } from "@/app/actions/users";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useErrorToast } from "@/hooks/use-error-toast";
import { RoleSelect } from "./role-select";
import { UserFormField } from "./user-form-field";

export function NewUserForm() {
  const [state, action, pending] = useActionState(createUserAction, {});
  useErrorToast(state.error);

  return (
    <section>
      <Link
        href="/secure/users"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <h2 className="mt-4 text-lg font-medium text-foreground">New user</h2>

      <form action={action} className="mt-6 space-y-5">
        <UserFormField label="Username">
          <Input name="username" required autoComplete="username" autoFocus />
        </UserFormField>
        <UserFormField label="Email">
          <Input name="email" type="email" required autoComplete="email" />
        </UserFormField>
        <UserFormField label="Password">
          <Input name="password" type="password" required minLength={8} autoComplete="new-password" />
        </UserFormField>
        <UserFormField label="Role">
          <RoleSelect initialRole="author" />
        </UserFormField>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex flex-col gap-2 pt-2 sm:flex-row">
          <Button type="submit" disabled={pending} className="w-full sm:w-auto">
            {pending ? "Creating..." : "Create user"}
          </Button>
          <Link href="/secure/users" className={buttonVariants({ variant: "ghost", className: "w-full sm:w-auto" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
