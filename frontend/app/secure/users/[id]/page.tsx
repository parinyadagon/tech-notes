import { notFound } from "next/navigation";
import { getUsers } from "@/lib/api.server";
import { requireAdminUser } from "../_lib/access";
import { EditUserForm } from "../_components/edit-user-form";

export default async function EditUserPage({ params }: { params: Promise<{ id: string }> }) {
  const currentUser = await requireAdminUser();
  const { id: idParam } = await params;
  const id = Number(idParam);
  if (!Number.isInteger(id) || id < 1) {
    notFound();
  }

  const users = await getUsers();
  const user = users.find((item) => item.id === id);
  if (!user) {
    notFound();
  }

  return <EditUserForm user={user} currentUserId={currentUser.id} />;
}
