"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { updateUserAction } from "@/app/actions/users";
import type { User } from "@/lib/api.server";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { useErrorToast } from "@/hooks/use-error-toast";
import { DeleteUserButton } from "./delete-user-button";
import { RoleSelect } from "./role-select";
import { UserFormField } from "./user-form-field";

export function EditUserForm({ user, currentUserId }: { user: User; currentUserId: number }) {
  const boundAction = updateUserAction.bind(null, user.id);
  const [state, action, pending] = useActionState(boundAction, {});
  const isCurrentUser = user.id === currentUserId;
  useErrorToast(state.error);

  return (
    <section>
      <Link
        href="/secure/users"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <div className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
        <div className="flex flex-wrap items-center gap-3">
          <h2 className="text-lg font-medium text-foreground">Edit user</h2>
          {isCurrentUser && (
            <Badge variant="outline" className="h-5 rounded px-1.5 font-mono text-[10px] uppercase tracking-wider">
              You
            </Badge>
          )}
        </div>
        <DeleteUserButton id={user.id} username={user.username} disabled={isCurrentUser} />
      </div>

      <form action={action} className="mt-6 space-y-5">
        <UserFormField label="Username">
          <Input name="username" required defaultValue={user.username} autoComplete="username" />
        </UserFormField>
        <UserFormField label="Email">
          <Input name="email" type="email" required defaultValue={user.email} autoComplete="email" />
        </UserFormField>
        <UserFormField label="Password">
          <Input name="password" type="password" minLength={8} autoComplete="new-password" placeholder="Leave blank to keep current password" />
        </UserFormField>
        <UserFormField label="Role">
          <RoleSelect initialRole={isCurrentUser ? "admin" : user.role} disabled={isCurrentUser} />
        </UserFormField>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex flex-col gap-2 pt-2 sm:flex-row">
          <Button type="submit" disabled={pending} className="w-full sm:w-auto">
            {pending ? "Saving..." : "Save changes"}
          </Button>
          <Link href="/secure/users" className={buttonVariants({ variant: "ghost", className: "w-full sm:w-auto" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
