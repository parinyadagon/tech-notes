"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import {
  createAICredential,
  getMe,
  replaceAICredential,
  saveAIAgentConfig,
  testAIAgentConfig,
  testAICredentialReplacement,
  testNewAICredential,
  testStoredAICredential,
  updateAICredentialName,
  type AIAgentConfigInput,
  type AIConfigTestResult,
  type AIProvider,
} from "@/lib/api.server";
import { publicActionError } from "./action-error";

export type AIConfigActionResult = {
  ok: boolean;
  error?: string;
  test?: AIConfigTestResult;
};

async function requireAdmin() {
  let user;
  try {
    user = await getMe();
  } catch {
    return redirect("/login");
  }
  if (user.role !== "admin") return redirect("/secure/articles");
  return user;
}

function failure(error: unknown, fallback: string): AIConfigActionResult {
  return { ok: false, error: publicActionError(error, fallback) };
}

export async function testNewCredentialAction(provider: AIProvider, apiKey: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  if (!apiKey.trim()) return { ok: false, error: "API key is required." };
  try {
    const test = await testNewAICredential({ provider, api_key: apiKey.trim() });
    return { ok: test.status === "passed", test, error: test.error || undefined };
  } catch (error) {
    return failure(error, "Credential test failed.");
  }
}

export async function testStoredCredentialAction(id: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  try {
    const test = await testStoredAICredential(id);
    return { ok: test.status === "passed", test, error: test.error || undefined };
  } catch (error) {
    return failure(error, "Credential test failed.");
  }
}

export async function createCredentialAction(name: string, testId: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  if (!name.trim()) return { ok: false, error: "Name is required." };
  try {
    await createAICredential({ name: name.trim(), test_id: testId });
    revalidatePath("/secure/ai-configuration");
    return { ok: true };
  } catch (error) {
    return failure(error, "Could not create credential profile.");
  }
}

export async function renameCredentialAction(id: string, name: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  if (!name.trim()) return { ok: false, error: "Name is required." };
  try {
    await updateAICredentialName(id, name.trim());
    revalidatePath("/secure/ai-configuration");
    return { ok: true };
  } catch (error) {
    return failure(error, "Could not update credential name.");
  }
}

export async function testCredentialReplacementAction(id: string, apiKey: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  if (!apiKey.trim()) return { ok: false, error: "New API key is required." };
  try {
    const test = await testAICredentialReplacement(id, apiKey.trim());
    return { ok: test.status === "passed", test, error: test.error || undefined };
  } catch (error) {
    return failure(error, "Replacement key test failed.");
  }
}

export async function replaceCredentialAction(id: string, testId: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  try {
    await replaceAICredential(id, testId);
    revalidatePath("/secure/ai-configuration");
    return { ok: true };
  } catch (error) {
    return failure(error, "Could not replace API key.");
  }
}

export async function testAgentConfigAction(agentId: string, input: AIAgentConfigInput): Promise<AIConfigActionResult> {
  await requireAdmin();
  try {
    const test = await testAIAgentConfig(agentId, input);
    return { ok: test.status === "passed", test, error: test.error || undefined };
  } catch (error) {
    return failure(error, "Agent configuration test failed.");
  }
}

export async function saveAgentConfigAction(agentId: string, testId: string): Promise<AIConfigActionResult> {
  await requireAdmin();
  try {
    await saveAIAgentConfig(agentId, testId);
    revalidatePath("/secure/ai-configuration");
    return { ok: true };
  } catch (error) {
    return failure(error, "Could not save agent configuration.");
  }
}
