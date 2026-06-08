import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("next/cache", () => ({
  revalidatePath: vi.fn(),
}));

vi.mock("next/navigation", () => ({
  redirect: vi.fn(),
}));

const mockCookieDelete = vi.fn();
vi.mock("next/headers", () => ({
  cookies: vi.fn(() => Promise.resolve({ delete: mockCookieDelete })),
}));

vi.mock("@/lib/action-toast.server", () => ({
  setActionToast: vi.fn(),
}));

vi.mock("@/lib/api.server", () => {
  class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.name = "ApiError";
      this.status = status;
    }
  }
  return {
    ApiError,
    getMe: vi.fn(),
    createUser: vi.fn(),
    updateUser: vi.fn(),
    deleteUser: vi.fn(),
  };
});

import { createUserAction, deleteUserAction, updateUserAction } from "@/app/actions/users";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { ApiError, createUser, deleteUser, getMe, updateUser } from "@/lib/api.server";

function makeFormData(fields: Record<string, string>): FormData {
  const formData = new FormData();
  Object.entries(fields).forEach(([key, value]) => formData.set(key, value));
  return formData;
}

const adminUser = {
  id: 7,
  username: "admin",
  email: "admin@example.com",
  role: "admin" as const,
};

const userForm = {
  username: "author",
  email: "author@example.com",
  password: "password123",
  role: "author",
};

describe("user actions", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(getMe).mockResolvedValue(adminUser);
  });

  it("creates a user with normalized payload and redirects", async () => {
    await createUserAction({}, makeFormData(userForm));

    expect(createUser).toHaveBeenCalledWith({
      username: "author",
      email: "author@example.com",
      password: "password123",
      role: "author",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/users");
    expect(redirect).toHaveBeenCalledWith("/secure/users");
  });

  it("defaults new users to author when role is omitted", async () => {
    await createUserAction({}, makeFormData({ ...userForm, role: "" }));

    expect(createUser).toHaveBeenCalledWith(expect.objectContaining({ role: "author" }));
  });

  it("returns friendly conflict error when username or email already exists", async () => {
    vi.mocked(createUser).mockRejectedValue(new ApiError(409, "resource already exists"));

    const result = await createUserAction({}, makeFormData(userForm));

    expect(result.error).toBe("Username or email already exists.");
    expect(redirect).not.toHaveBeenCalled();
  });

  it("updates a user and omits a blank password", async () => {
    await updateUserAction(8, {}, makeFormData({ ...userForm, password: "" }));

    expect(updateUser).toHaveBeenCalledWith(8, {
      username: "author",
      email: "author@example.com",
      role: "author",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/users");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/users/8");
    expect(redirect).toHaveBeenCalledWith("/secure/users");
  });

  it("rejects removing the current admin user's own admin role", async () => {
    const result = await updateUserAction(7, {}, makeFormData({ ...userForm, role: "author", password: "" }));

    expect(result.error).toBe("You cannot remove your own admin role.");
    expect(updateUser).not.toHaveBeenCalled();
  });

  it("clears the session cookie and redirects to login after self password update", async () => {
    await updateUserAction(7, {}, makeFormData({ ...userForm, username: "admin", email: "admin@example.com", role: "admin", password: "newpass123" }));

    expect(updateUser).toHaveBeenCalledWith(7, {
      username: "admin",
      email: "admin@example.com",
      role: "admin",
      password: "newpass123",
    });
    expect(mockCookieDelete).toHaveBeenCalledWith("session_id");
    expect(redirect).toHaveBeenCalledWith("/login");
    expect(redirect).not.toHaveBeenCalledWith("/secure/users");
  });

  it("guards against deleting the current user", async () => {
    await deleteUserAction(7);

    expect(deleteUser).not.toHaveBeenCalled();
    expect(redirect).toHaveBeenCalledWith("/secure/users");
  });

  it("deletes another user and refreshes the users page", async () => {
    await deleteUserAction(8);

    expect(deleteUser).toHaveBeenCalledWith(8);
    expect(revalidatePath).toHaveBeenCalledWith("/secure/users");
    expect(redirect).toHaveBeenCalledWith("/secure/users");
  });
});
