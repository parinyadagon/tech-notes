import { getAIAgentConfigs, getAICredentials } from "@/lib/api.server";
import { requireAdminUser } from "../users/_lib/access";
import { AIConfigurationManager } from "./_components/ai-configuration-manager";

export default async function AIConfigurationPage() {
  await requireAdminUser();
  const [credentials, agents] = await Promise.all([
    getAICredentials(),
    getAIAgentConfigs(),
  ]);

  return (
    <section className="space-y-6">
      <div>
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Article Generator</p>
        <h2 className="mt-2 text-xl font-semibold tracking-tight text-foreground">AI configuration</h2>
        <p className="mt-1 max-w-2xl text-sm text-muted-foreground">
          Manage credential profiles and the fixed model settings used by new generation work.
        </p>
      </div>
      <AIConfigurationManager credentials={credentials} agents={agents} />
    </section>
  );
}
