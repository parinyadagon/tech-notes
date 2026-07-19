"use client";

import { useMemo, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { CheckCircle2, Eye, KeyRound, Pencil, Plus, RefreshCw, Settings2 } from "lucide-react";
import { toast } from "sonner";
import {
  createCredentialAction,
  renameCredentialAction,
  replaceCredentialAction,
  saveAgentConfigAction,
  testAgentConfigAction,
  testCredentialReplacementAction,
  testNewCredentialAction,
  testStoredCredentialAction,
} from "@/app/actions/ai-config";
import { Tabs, TabsList, TabsTrigger } from "@/components/animate-ui/components/animate/tabs";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import type { AIAgentConfig, AIAgentConfigInput, AICredentialProfile, AIProvider, AIReasoning } from "@/lib/api.server";

type AgentDialogMode = "detail" | "edit";
type CredentialMode = "create" | "detail" | "rename" | "replace";

const PROVIDERS: AIProvider[] = ["openai", "gemini", "deepseek"];
const REASONING: AIReasoning[] = ["off", "low", "medium", "high"];

function label(value: string) {
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function AIConfigurationManager({ credentials, agents }: { credentials: AICredentialProfile[]; agents: AIAgentConfig[] }) {
  const router = useRouter();
  const [tab, setTab] = useState("agents");
  const [pending, startTransition] = useTransition();
  const [agentOpen, setAgentOpen] = useState(false);
  const [agentDialogMode, setAgentDialogMode] = useState<AgentDialogMode>("detail");
  const [selectedAgent, setSelectedAgent] = useState<AIAgentConfig | null>(null);
  const [agentForm, setAgentForm] = useState<AIAgentConfigInput | null>(null);
  const [agentTestId, setAgentTestId] = useState("");
  const [credentialOpen, setCredentialOpen] = useState(false);
  const [credentialMode, setCredentialMode] = useState<CredentialMode>("create");
  const [selectedCredential, setSelectedCredential] = useState<AICredentialProfile | null>(null);
  const [credentialName, setCredentialName] = useState("");
  const [provider, setProvider] = useState<AIProvider>("openai");
  const [apiKey, setApiKey] = useState("");
  const [credentialTestId, setCredentialTestId] = useState("");
  const [testingCredentialId, setTestingCredentialId] = useState<string | null>(null);

  const configuredCount = agents.filter((agent) => agent.configured).length;
  const credentialById = useMemo(() => new Map(credentials.map((item) => [item.id, item])), [credentials]);
  const agentReadOnly = agentDialogMode === "detail";

  function refresh(message: string) {
    toast.success(message);
    router.refresh();
  }

  function openAgent(agent: AIAgentConfig, mode: AgentDialogMode) {
    setAgentDialogMode(mode);
    setSelectedAgent(agent);
    setAgentForm({
      credential_profile_id: agent.credential_profile_id || credentials[0]?.id || "",
      model: agent.model,
      temperature: agent.temperature,
      reasoning: agent.reasoning,
      request_timeout_seconds: agent.request_timeout_seconds,
      max_retries: agent.max_retries,
    });
    setAgentTestId("");
    setAgentOpen(true);
  }

  function updateAgent<K extends keyof AIAgentConfigInput>(key: K, value: AIAgentConfigInput[K]) {
    setAgentForm((current) => (current ? { ...current, [key]: value } : current));
    setAgentTestId("");
  }

  function runAgentTest() {
    if (!selectedAgent || !agentForm) return;
    startTransition(async () => {
      const result = await testAgentConfigAction(selectedAgent.agent_id, agentForm);
      if (result.ok && result.test) {
        setAgentTestId(result.test.test_id);
        toast.success("Agent configuration passed");
      } else {
        setAgentTestId("");
        toast.error(result.error ?? "Agent configuration failed");
      }
    });
  }

  function saveAgent() {
    if (!selectedAgent || !agentTestId) return;
    startTransition(async () => {
      const result = await saveAgentConfigAction(selectedAgent.agent_id, agentTestId);
      if (!result.ok) {
        toast.error(result.error ?? "Could not save configuration");
        return;
      }
      setAgentOpen(false);
      refresh(`${label(selectedAgent.agent_id)} configuration saved`);
    });
  }

  function openCredential(mode: CredentialMode, credential?: AICredentialProfile) {
    setCredentialMode(mode);
    setSelectedCredential(credential ?? null);
    setCredentialName(credential?.name ?? "");
    setProvider(credential?.provider ?? "openai");
    setApiKey("");
    setCredentialTestId("");
    setCredentialOpen(true);
  }

  function runCredentialTest() {
    startTransition(async () => {
      const result = credentialMode === "replace" && selectedCredential
        ? await testCredentialReplacementAction(selectedCredential.id, apiKey)
        : await testNewCredentialAction(provider, apiKey);
      if (result.ok && result.test) {
        setCredentialTestId(result.test.test_id);
        toast.success("Credential passed authentication");
      } else {
        setCredentialTestId("");
        toast.error(result.error ?? "Credential test failed");
      }
    });
  }

  function saveCredential() {
    startTransition(async () => {
      let result;
      if (credentialMode === "create") result = await createCredentialAction(credentialName, credentialTestId);
      else if (credentialMode === "rename" && selectedCredential) result = await renameCredentialAction(selectedCredential.id, credentialName);
      else if (credentialMode === "replace" && selectedCredential) result = await replaceCredentialAction(selectedCredential.id, credentialTestId);
      else return;
      if (!result.ok) {
        toast.error(result.error ?? "Could not save credential profile");
        return;
      }
      setCredentialOpen(false);
      refresh(credentialMode === "replace" ? "API key replaced" : "Credential profile saved");
    });
  }

  function testStored(credential: AICredentialProfile) {
    if (testingCredentialId !== null) return;
    setTestingCredentialId(credential.id);
    startTransition(async () => {
      try {
        const result = await testStoredCredentialAction(credential.id);
        if (result.ok) toast.success(`${credential.name} passed authentication`);
        else toast.error(result.error ?? "Credential test failed");
      } finally {
        setTestingCredentialId(null);
      }
    });
  }

  return (
    <div className="flex flex-col gap-5">
      <div className="grid gap-3 sm:grid-cols-2">
        <Card size="sm">
          <CardHeader>
            <CardTitle>Agent readiness</CardTitle>
            <CardDescription>{configuredCount} of {agents.length} agents configured</CardDescription>
          </CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader>
            <CardTitle>Credential profiles</CardTitle>
            <CardDescription>{credentials.length} saved profile{credentials.length === 1 ? "" : "s"}; API keys are always masked</CardDescription>
          </CardHeader>
        </Card>
      </div>

      {configuredCount !== agents.length && (
        <Alert>
          <Settings2 />
          <AlertTitle>Configuration incomplete</AlertTitle>
          <AlertDescription>Configure and test all eight fixed agents before switching the production worker to BlogX mode.</AlertDescription>
        </Alert>
      )}

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="agents">Agents</TabsTrigger>
          <TabsTrigger value="credentials">Credentials</TabsTrigger>
        </TabsList>
      </Tabs>

      {tab === "agents" ? (
        <section className="flex flex-col gap-4">
          <div>
            <h2 className="font-heading text-lg font-medium">Agents</h2>
            <p className="text-sm text-muted-foreground">Changes affect new jobs and suggestions immediately after Save. Running jobs keep their existing snapshot.</p>
          </div>
          <ul className="flex flex-col gap-3">
            {agents.map((agent) => (
              <li key={agent.agent_id}>
              <Card size="sm">
                <CardHeader>
                  <CardTitle>{label(agent.agent_id)}</CardTitle>
                  <CardDescription>{agent.provider ? label(agent.provider) : "Provider not selected"}</CardDescription>
                  <CardAction>
                    <Badge variant={agent.configured ? "default" : "outline"}>{agent.configured ? "Configured" : "Required"}</Badge>
                  </CardAction>
                </CardHeader>
                <CardContent>
                  <dl className="flex flex-wrap gap-x-6 gap-y-2">
                    <div className="flex min-w-48 flex-1 items-baseline gap-2">
                      <dt className="text-muted-foreground">Credential</dt>
                      <dd className="truncate font-medium">{agent.credential_name || credentialById.get(agent.credential_profile_id)?.name || "—"}</dd>
                    </div>
                    <div className="flex min-w-48 flex-1 items-baseline gap-2">
                      <dt className="text-muted-foreground">Model</dt>
                      <dd className="truncate font-mono text-xs">{agent.model || "—"}</dd>
                    </div>
                    <div className="flex items-baseline gap-2">
                      <dt className="text-muted-foreground">Temperature</dt>
                      <dd>{agent.temperature}</dd>
                    </div>
                    <div className="flex items-baseline gap-2">
                      <dt className="text-muted-foreground">Reasoning</dt>
                      <dd>{label(agent.reasoning)}</dd>
                    </div>
                    <div className="flex items-baseline gap-2">
                      <dt className="text-muted-foreground">Timeout</dt>
                      <dd>{agent.request_timeout_seconds}s</dd>
                    </div>
                    <div className="flex items-baseline gap-2">
                      <dt className="text-muted-foreground">Retries</dt>
                      <dd>{agent.max_retries}</dd>
                    </div>
                  </dl>
                </CardContent>
                <CardFooter className="justify-end gap-2">
                  <Button variant="ghost" size="sm" onClick={() => openAgent(agent, "detail")}>
                    <Eye data-icon="inline-start" /> Details
                  </Button>
                  <Button variant="outline" size="sm" onClick={() => openAgent(agent, "edit")}>
                    <Pencil data-icon="inline-start" /> Edit
                  </Button>
                </CardFooter>
              </Card>
              </li>
            ))}
          </ul>
        </section>
      ) : (
        <section className="flex flex-col gap-4">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div>
              <h2 className="font-heading text-lg font-medium">Credentials</h2>
              <p className="text-sm text-muted-foreground">Provider cannot be changed after creation. Profiles cannot be deleted.</p>
            </div>
            <Button size="sm" onClick={() => openCredential("create")}>
              <Plus data-icon="inline-start" /> New credential
            </Button>
          </div>
          <ul className="flex flex-col gap-3">
            {credentials.length === 0 ? (
              <li>
              <Card size="sm">
                <CardHeader>
                  <CardTitle>No credential profiles</CardTitle>
                  <CardDescription>Create a profile before configuring an agent.</CardDescription>
                </CardHeader>
                <CardFooter className="justify-end">
                  <Button size="sm" onClick={() => openCredential("create")}>
                    <Plus data-icon="inline-start" /> New credential
                  </Button>
                </CardFooter>
              </Card>
              </li>
            ) : credentials.map((credential) => {
              const usageCount = agents.filter((agent) => agent.credential_profile_id === credential.id).length;
              const isTesting = testingCredentialId === credential.id;
              return (
                <li key={credential.id}>
                <Card size="sm">
                  <CardHeader>
                    <CardTitle>{credential.name}</CardTitle>
                    <CardDescription className="font-mono text-xs">{credential.masked_api_key}</CardDescription>
                    <CardAction><Badge variant="secondary">{label(credential.provider)}</Badge></CardAction>
                  </CardHeader>
                  <CardContent>
                    <dl className="flex flex-wrap gap-x-6 gap-y-2">
                      <div className="flex items-baseline gap-2">
                        <dt className="text-muted-foreground">Used by</dt>
                        <dd>{usageCount} agent{usageCount === 1 ? "" : "s"}</dd>
                      </div>
                      <div className="flex items-baseline gap-2">
                        <dt className="text-muted-foreground">Updated</dt>
                        <dd className="text-xs">{new Date(credential.updated_at).toLocaleString()}</dd>
                      </div>
                    </dl>
                  </CardContent>
                  <CardFooter className="justify-end gap-2">
                    <Button size="sm" variant="ghost" aria-busy={isTesting} disabled={testingCredentialId !== null} onClick={() => testStored(credential)}>
                      {isTesting ? <Spinner data-icon="inline-start" /> : <CheckCircle2 data-icon="inline-start" />} Test
                    </Button>
                    <Button size="sm" variant="outline" onClick={() => openCredential("detail", credential)}>
                      <Eye data-icon="inline-start" /> Details
                    </Button>
                  </CardFooter>
                </Card>
                </li>
              );
            })}
          </ul>
        </section>
      )}

      <Dialog open={agentOpen} onOpenChange={setAgentOpen}>
        <DialogContent className="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{agentReadOnly ? "Agent details" : "Edit agent"}: {selectedAgent ? label(selectedAgent.agent_id) : "Agent"}</DialogTitle>
            <DialogDescription>{agentReadOnly ? "Review the active configuration for this agent." : "Test the complete model and parameter set before Save."}</DialogDescription>
          </DialogHeader>
          {agentReadOnly && selectedAgent ? (
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-3">
              <dt className="text-muted-foreground">Status</dt>
              <dd className="text-right"><Badge variant={selectedAgent.configured ? "default" : "outline"}>{selectedAgent.configured ? "Configured" : "Required"}</Badge></dd>
              <dt className="text-muted-foreground">Credential</dt>
              <dd className="truncate text-right font-medium">{selectedAgent.configured ? selectedAgent.credential_name || credentialById.get(selectedAgent.credential_profile_id)?.name || "—" : "Not configured"}</dd>
              <dt className="text-muted-foreground">Provider</dt>
              <dd className="text-right">{selectedAgent.configured && selectedAgent.provider ? label(selectedAgent.provider) : "—"}</dd>
              <dt className="text-muted-foreground">Model</dt>
              <dd className="truncate text-right font-mono text-xs">{selectedAgent.configured ? selectedAgent.model || "—" : "—"}</dd>
              <dt className="text-muted-foreground">Temperature</dt>
              <dd className="text-right">{selectedAgent.configured ? selectedAgent.temperature : "—"}</dd>
              <dt className="text-muted-foreground">Reasoning</dt>
              <dd className="text-right">{selectedAgent.configured ? label(selectedAgent.reasoning) : "—"}</dd>
              <dt className="text-muted-foreground">Timeout</dt>
              <dd className="text-right">{selectedAgent.configured ? `${selectedAgent.request_timeout_seconds}s` : "—"}</dd>
              <dt className="text-muted-foreground">Retries</dt>
              <dd className="text-right">{selectedAgent.configured ? selectedAgent.max_retries : "—"}</dd>
            </dl>
          ) : agentForm && (
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="agent-credential">Credential profile</FieldLabel>
                <Select value={agentForm.credential_profile_id} onValueChange={(value) => updateAgent("credential_profile_id", value ?? "")}>
                  <SelectTrigger id="agent-credential" className="w-full">
                    <SelectValue>{(value: string | null) => value ? credentialById.get(value)?.name ?? value : "Select credential"}</SelectValue>
                  </SelectTrigger>
                  <SelectContent><SelectGroup>{credentials.map((item) => <SelectItem key={item.id} value={item.id}>{item.name} · {label(item.provider)}</SelectItem>)}</SelectGroup></SelectContent>
                </Select>
              </Field>
              <Field>
                <FieldLabel htmlFor="agent-model">Model ID</FieldLabel>
                <Input id="agent-model" value={agentForm.model} onChange={(event) => updateAgent("model", event.target.value)} />
              </Field>
              <FieldGroup className="grid sm:grid-cols-2">
                <Field>
                  <FieldLabel htmlFor="temperature">Temperature</FieldLabel>
                  <Input id="temperature" type="number" min="0" max="2" step="0.1" value={agentForm.temperature} onChange={(event) => updateAgent("temperature", Number(event.target.value))} />
                </Field>
                <Field>
                  <FieldLabel htmlFor="agent-reasoning">Reasoning</FieldLabel>
                  <Select value={agentForm.reasoning} onValueChange={(value) => updateAgent("reasoning", value as AIReasoning)}>
                    <SelectTrigger id="agent-reasoning" className="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent><SelectGroup>{REASONING.map((item) => <SelectItem key={item} value={item}>{label(item)}</SelectItem>)}</SelectGroup></SelectContent>
                  </Select>
                </Field>
              </FieldGroup>
              <FieldGroup className="grid sm:grid-cols-2">
                <Field>
                  <FieldLabel htmlFor="timeout">Timeout (seconds)</FieldLabel>
                  <Input id="timeout" type="number" min="10" max="600" value={agentForm.request_timeout_seconds} onChange={(event) => updateAgent("request_timeout_seconds", Number(event.target.value))} />
                </Field>
                <Field>
                  <FieldLabel htmlFor="retries">Max retries</FieldLabel>
                  <Input id="retries" type="number" min="0" max="5" value={agentForm.max_retries} onChange={(event) => updateAgent("max_retries", Number(event.target.value))} />
                </Field>
              </FieldGroup>
              {agentTestId && <Alert><CheckCircle2 /><AlertTitle>Test passed</AlertTitle><AlertDescription>This exact candidate can now be saved once.</AlertDescription></Alert>}
            </FieldGroup>
          )}
          <DialogFooter>
            {agentReadOnly ? (
              <>
                <DialogClose render={<Button variant="outline" />}>Close</DialogClose>
                <Button onClick={() => setAgentDialogMode("edit")}><Pencil data-icon="inline-start" /> Edit</Button>
              </>
            ) : (
              <>
                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                <Button variant="outline" disabled={pending || !agentForm?.credential_profile_id || !agentForm?.model} onClick={runAgentTest}>
                  {pending && <Spinner data-icon="inline-start" />} Test
                </Button>
                <Button disabled={pending || !agentTestId} onClick={saveAgent}>Save</Button>
              </>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={credentialOpen} onOpenChange={setCredentialOpen}>
        <DialogContent className="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{credentialMode === "create" ? "New credential" : credentialMode === "detail" ? "Credential details" : credentialMode === "rename" ? "Edit credential name" : "Replace API key"}</DialogTitle>
            <DialogDescription>{credentialMode === "detail" ? "Review this profile and choose what you want to update." : credentialMode === "replace" ? `Replace the key for ${selectedCredential?.name}. Existing agents keep the same profile.` : "Credential API keys are never returned to the browser after Save."}</DialogDescription>
          </DialogHeader>

          {credentialMode === "detail" && selectedCredential ? (
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-3">
              <dt className="text-muted-foreground">Name</dt><dd className="text-right font-medium">{selectedCredential.name}</dd>
              <dt className="text-muted-foreground">Provider</dt><dd className="text-right">{label(selectedCredential.provider)}</dd>
              <dt className="text-muted-foreground">API key</dt><dd className="truncate text-right font-mono text-xs">{selectedCredential.masked_api_key}</dd>
              <dt className="text-muted-foreground">Used by</dt><dd className="text-right">{agents.filter((agent) => agent.credential_profile_id === selectedCredential.id).length} agents</dd>
              <dt className="text-muted-foreground">Updated</dt><dd className="text-right text-xs">{new Date(selectedCredential.updated_at).toLocaleString()}</dd>
            </dl>
          ) : (
            <FieldGroup>
              {credentialMode !== "replace" && (
                <Field>
                  <FieldLabel htmlFor="credential-name">Name</FieldLabel>
                  <Input id="credential-name" value={credentialName} onChange={(event) => setCredentialName(event.target.value)} />
                </Field>
              )}
              {credentialMode === "create" && (
                <Field>
                  <FieldLabel htmlFor="credential-provider">Provider</FieldLabel>
                  <Select value={provider} onValueChange={(value) => { setProvider(value as AIProvider); setCredentialTestId(""); }}>
                    <SelectTrigger id="credential-provider" className="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent><SelectGroup>{PROVIDERS.map((item) => <SelectItem key={item} value={item}>{label(item)}</SelectItem>)}</SelectGroup></SelectContent>
                  </Select>
                  <FieldDescription>Provider is fixed after creation.</FieldDescription>
                </Field>
              )}
              {credentialMode !== "rename" && (
                <Field>
                  <FieldLabel htmlFor="api-key">API key</FieldLabel>
                  <Input id="api-key" type="password" autoComplete="new-password" value={apiKey} onChange={(event) => { setApiKey(event.target.value); setCredentialTestId(""); }} />
                </Field>
              )}
              {credentialTestId && <Alert><KeyRound /><AlertTitle>Authentication passed</AlertTitle><AlertDescription>The tested key can now be saved once.</AlertDescription></Alert>}
            </FieldGroup>
          )}

          <DialogFooter>
            {credentialMode === "detail" && selectedCredential ? (
              <>
                <DialogClose render={<Button variant="outline" />}>Close</DialogClose>
                <Button variant="ghost" aria-busy={testingCredentialId === selectedCredential.id} disabled={testingCredentialId !== null} onClick={() => testStored(selectedCredential)}>
                  {testingCredentialId === selectedCredential.id ? <Spinner data-icon="inline-start" /> : <CheckCircle2 data-icon="inline-start" />} Test
                </Button>
                <Button variant="outline" onClick={() => openCredential("rename", selectedCredential)}><Pencil data-icon="inline-start" /> Edit name</Button>
                <Button onClick={() => openCredential("replace", selectedCredential)}><RefreshCw data-icon="inline-start" /> Replace key</Button>
              </>
            ) : (
              <>
                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                {credentialMode !== "rename" && <Button variant="outline" disabled={pending || !apiKey} onClick={runCredentialTest}>{pending && <Spinner data-icon="inline-start" />} Test key</Button>}
                <Button disabled={pending || ((!credentialName && credentialMode !== "replace") || (credentialMode !== "rename" && !credentialTestId))} onClick={saveCredential}>Save</Button>
              </>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
