import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { testStoredCredentialAction } from "@/app/actions/ai-config";
import type { AIAgentConfig, AICredentialProfile } from "@/lib/api.server";
import { AIConfigurationManager } from "../ai-configuration-manager";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: vi.fn() }),
}));

vi.mock("sonner", () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}));

vi.mock("@/app/actions/ai-config", () => ({
  createCredentialAction: vi.fn(),
  renameCredentialAction: vi.fn(),
  replaceCredentialAction: vi.fn(),
  saveAgentConfigAction: vi.fn(),
  testAgentConfigAction: vi.fn(),
  testCredentialReplacementAction: vi.fn(),
  testNewCredentialAction: vi.fn(),
  testStoredCredentialAction: vi.fn(),
}));

const credentials: AICredentialProfile[] = [
  {
    id: "credential-openai",
    name: "Primary OpenAI",
    provider: "openai",
    masked_api_key: "••••1234",
    created_at: "2026-07-19T00:00:00Z",
    updated_at: "2026-07-19T00:00:00Z",
  },
  {
    id: "credential-deepseek",
    name: "Primary DeepSeek",
    provider: "deepseek",
    masked_api_key: "••••5678",
    created_at: "2026-07-19T00:00:00Z",
    updated_at: "2026-07-19T00:00:00Z",
  },
];

const agents: AIAgentConfig[] = [
  {
    agent_id: "writer",
    credential_profile_id: "",
    model: "",
    temperature: 0.7,
    reasoning: "off",
    request_timeout_seconds: 180,
    max_retries: 2,
    configured: false,
  },
];

function cardNamed(name: string) {
  const card = screen.getByText(name).closest('[data-slot="card"]');
  if (!card) throw new Error(`Card not found: ${name}`);
  return card;
}

describe("AIConfigurationManager", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("does not show an unsaved fallback credential in agent details", async () => {
    const user = userEvent.setup();
    render(<AIConfigurationManager credentials={credentials} agents={agents} />);

    await user.click(within(cardNamed("Writer")).getByRole("button", { name: /details/i }));

    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText("Not configured")).toBeInTheDocument();
    expect(within(dialog).queryByText("Primary OpenAI")).not.toBeInTheDocument();
  });

  it("defaults an unconfigured agent to the first credential in edit mode", async () => {
    const user = userEvent.setup();
    render(<AIConfigurationManager credentials={credentials} agents={agents} />);

    await user.click(within(cardNamed("Writer")).getByRole("button", { name: /^edit$/i }));

    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByRole("combobox", { name: /credential profile/i })).toHaveTextContent("Primary OpenAI");
  });

  it("keeps the first credential fallback when entering edit from details", async () => {
    const user = userEvent.setup();
    render(<AIConfigurationManager credentials={credentials} agents={agents} />);

    await user.click(within(cardNamed("Writer")).getByRole("button", { name: /details/i }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText("Not configured")).toBeInTheDocument();

    await user.click(within(dialog).getByRole("button", { name: /^edit$/i }));

    expect(within(dialog).getByRole("combobox", { name: /credential profile/i })).toHaveTextContent("Primary OpenAI");
  });

  it.each([
    { label: "success", result: { ok: true } },
    { label: "failure", result: { ok: false, error: "Credential test failed" } },
  ])("shows and clears loading only for the tested credential after $label", async ({ result }) => {
    const user = userEvent.setup();
    let resolveTest: ((value: typeof result) => void) | undefined;
    vi.mocked(testStoredCredentialAction).mockReturnValue(new Promise((resolve) => { resolveTest = resolve; }));
    render(<AIConfigurationManager credentials={credentials} agents={agents} />);

    await user.click(screen.getByRole("tab", { name: "Credentials" }));
    const openAIButton = within(cardNamed("Primary OpenAI")).getByRole("button", { name: /test/i });
    const deepSeekButton = within(cardNamed("Primary DeepSeek")).getByRole("button", { name: /test/i });
    await user.click(openAIButton);

    expect(openAIButton).toHaveAttribute("aria-busy", "true");
    expect(deepSeekButton).toHaveAttribute("aria-busy", "false");
    expect(within(cardNamed("Primary OpenAI")).getByRole("status", { name: "Loading" })).toBeInTheDocument();
    expect(within(cardNamed("Primary DeepSeek")).queryByRole("status", { name: "Loading" })).not.toBeInTheDocument();

    await act(async () => resolveTest?.(result));

    await waitFor(() => {
      expect(openAIButton).toHaveAttribute("aria-busy", "false");
      expect(within(cardNamed("Primary OpenAI")).queryByRole("status", { name: "Loading" })).not.toBeInTheDocument();
    });
  });
});
