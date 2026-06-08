"use client";

import { useState } from "react";
import type { Role } from "@/lib/api.server";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

function isRole(value: string | null): value is Role {
  return value === "admin" || value === "author";
}

export function RoleSelect({ initialRole, disabled = false }: { initialRole: Role; disabled?: boolean }) {
  const [role, setRole] = useState<Role>(initialRole);

  return (
    <>
      <input type="hidden" name="role" value={role} />
      <Select
        value={role}
        disabled={disabled}
        onValueChange={(value) => {
          if (isRole(value)) setRole(value);
        }}>
        <SelectTrigger className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="author">Author</SelectItem>
          <SelectItem value="admin">Admin</SelectItem>
        </SelectContent>
      </Select>
    </>
  );
}
