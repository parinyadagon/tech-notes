import { requireAdminUser } from "../_lib/access";
import { NewUserForm } from "../_components/new-user-form";

export default async function NewUserPage() {
  await requireAdminUser();
  return <NewUserForm />;
}
