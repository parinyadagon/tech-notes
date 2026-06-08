import { redirect } from "next/navigation";
import { getMe, type User } from "@/lib/api.server";

export async function requireAdminUser(): Promise<User> {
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
