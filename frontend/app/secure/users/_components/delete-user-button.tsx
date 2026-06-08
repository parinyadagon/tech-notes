"use client";

import { useTransition } from "react";
import { Trash2 } from "lucide-react";
import { deleteUserAction } from "@/app/actions/users";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";

export function DeleteUserButton({ id, username, disabled = false }: { id: number; username: string; disabled?: boolean }) {
  const [pending, startTransition] = useTransition();

  function handleDelete() {
    startTransition(() => {
      void deleteUserAction(id);
    });
  }

  if (disabled) {
    return (
      <Button size="sm" variant="ghost" disabled aria-label={`Delete ${username}`} className="flex-1 sm:flex-none">
        <Trash2 size={14} />
      </Button>
    );
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger render={<Button size="sm" variant="ghost" disabled={pending} aria-label={`Delete ${username}`} className="flex-1 sm:flex-none" />}>
        <Trash2 size={14} />
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete user?</AlertDialogTitle>
          <AlertDialogDescription>
            This will permanently delete &quot;{username}&quot;. Authored content will remain, but this account will no longer be able to sign in.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
          <AlertDialogAction variant="destructive" disabled={pending} onClick={handleDelete}>
            {pending ? "Deleting..." : "Delete"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
