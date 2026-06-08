"use server";

import { revalidatePath } from "next/cache";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import {
  ApiError,
  createUser,
  deleteUser,
  getMe,
  updateUser,
  type Role,
  type User,
  type UpdateUserPayload,
} from "@/lib/api.server";
import { setActionToast } from "@/lib/action-toast.server";
import { publicActionError } from "./action-error";

export type UserActionState = { error?: string };

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function parseRole(value: FormDataEntryValue | null): Role | null {
  if (value === "admin" || value === "author") return value;
  return null;
}

function readBaseFields(formData: FormData) {
  const username = String(formData.get("username") ?? "").trim();
  const email = String(formData.get("email") ?? "").trim();
  const password = String(formData.get("password") ?? "");
  const roleValue = formData.get("role");
  const role = roleValue == null || roleValue === "" ? "author" : parseRole(roleValue);
  return { username, email, password, role };
}

function validateBase(username: string, email: string, role: Role | null): string | null {
  if (!username) return "Username is required.";
  if (username.length < 2) return "Username must be at least 2 characters.";
  if (!email) return "Email is required.";
  if (!EMAIL_RE.test(email)) return "Enter a valid email address.";
  if (!role) return "Role must be admin or author.";
  return null;
}

function userMutationError(err: unknown, fallback: string): string {
  if (err instanceof ApiError && err.status === 409) {
    return "Username or email already exists.";
  }
  return publicActionError(err, fallback);
}

async function requireAdminUser(): Promise<User> {
  let user: User;
  try {
    user = await getMe();
  } catch {
    return redirect("/login");
  }
  if (user.role !== "admin") {
    return redirect("/secure/articles");
  }
  return user;
}

export async function createUserAction(_prev: UserActionState, formData: FormData): Promise<UserActionState> {
  await requireAdminUser();
  const { username, email, password, role } = readBaseFields(formData);
  const baseError = validateBase(username, email, role);
  if (baseError) return { error: baseError };
  if (!role) return { error: "Role must be admin or author." };
  if (!password) return { error: "Password is required." };
  if (password.length < 8) return { error: "Password must be at least 8 characters." };

  try {
    await createUser({ username, email, password, role });
  } catch (err) {
    return { error: userMutationError(err, "Failed to create user.") };
  }

  revalidatePath("/secure/users");
  await setActionToast({ type: "success", message: "User created", description: `${username} can now sign in.` });
  return redirect("/secure/users");
}

export async function updateUserAction(id: number, _prev: UserActionState, formData: FormData): Promise<UserActionState> {
  const currentUser = await requireAdminUser();
  const { username, email, password, role } = readBaseFields(formData);
  const baseError = validateBase(username, email, role);
  if (baseError) return { error: baseError };
  if (!role) return { error: "Role must be admin or author." };
  if (currentUser.id === id && role !== "admin") {
    return { error: "You cannot remove your own admin role." };
  }
  if (password && password.length < 8) {
    return { error: "Password must be at least 8 characters." };
  }

  const payload: UpdateUserPayload = { username, email, role };
  const passwordChanged = password.length > 0;
  if (passwordChanged) {
    payload.password = password;
  }

  try {
    await updateUser(id, payload);
  } catch (err) {
    return { error: userMutationError(err, "Failed to update user.") };
  }

  revalidatePath("/secure/users");
  revalidatePath(`/secure/users/${id}`);

  if (currentUser.id === id && passwordChanged) {
    const cookieStore = await cookies();
    cookieStore.delete("session_id");
    await setActionToast({ type: "success", message: "Password updated", description: "Sign in again to continue." });
    return redirect("/login");
  }

  await setActionToast({ type: "success", message: "User updated", description: "Your changes were saved." });
  return redirect("/secure/users");
}

export async function deleteUserAction(id: number): Promise<void> {
  const currentUser = await requireAdminUser();
  if (currentUser.id === id) {
    await setActionToast({ type: "error", message: "You cannot delete your own account." });
    return redirect("/secure/users");
  }

  let failed = false;
  try {
    await deleteUser(id);
  } catch {
    failed = true;
  }

  revalidatePath("/secure/users");
  await setActionToast(
    failed
      ? { type: "error", message: "User delete failed", description: "The list was refreshed, but the user may still exist." }
      : { type: "success", message: "User deleted" },
  );
  return redirect("/secure/users");
}
