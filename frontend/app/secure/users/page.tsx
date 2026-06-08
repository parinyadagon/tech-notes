import Link from "next/link";
import { Pencil, Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { getUsers } from "@/lib/api.server";
import { requireAdminUser } from "./_lib/access";
import { DeleteUserButton } from "./_components/delete-user-button";

function roleBadgeClass(role: string) {
  return role === "admin"
    ? "bg-sky-500/10 text-sky-700 ring-1 ring-sky-500/20 dark:text-sky-300"
    : "bg-muted text-muted-foreground ring-1 ring-border";
}

export default async function SecureUsersPage() {
  const currentUser = await requireAdminUser();
  const users = await getUsers();

  return (
    <section>
      <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2 className="text-lg font-medium text-foreground">Users</h2>
        <Link href="/secure/users/new" className={buttonVariants({ size: "sm", className: "w-full leading-none sm:w-auto" })}>
          <Plus className="size-3.5 translate-y-px" />
          <span>New user</span>
        </Link>
      </div>

      {users.length === 0 ? (
        <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">No users yet.</p>
      ) : (
        <ul className="divide-y divide-border border-y border-border">
          {users.map((user) => {
            const isCurrentUser = user.id === currentUser.id;
            return (
              <li key={user.id} className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="min-w-0 basis-full text-sm font-medium text-foreground sm:basis-auto sm:truncate">{user.username}</p>
                    <span className={`shrink-0 rounded-full px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider ${roleBadgeClass(user.role)}`}>
                      {user.role}
                    </span>
                    {isCurrentUser && (
                      <Badge variant="outline" className="h-5 rounded px-1.5 font-mono text-[10px] uppercase tracking-wider">
                        You
                      </Badge>
                    )}
                  </div>
                  <p className="mt-1 truncate text-xs text-muted-foreground">{user.email}</p>
                </div>
                <div className="flex w-full shrink-0 gap-2 sm:w-auto">
                  <Link href={`/secure/users/${user.id}`} className={buttonVariants({ size: "sm", variant: "outline", className: "flex-1 sm:flex-none" })}>
                    <Pencil size={14} /> Edit
                  </Link>
                  <DeleteUserButton id={user.id} username={user.username} disabled={isCurrentUser} />
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
