"use client";

import { useMemo, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { CheckCircle2, KeyRound, Pencil, Plus, RefreshCw, Settings2 } from "lucide-react";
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
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Spinner } from "@/components/ui/spinner";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { AIAgentConfig, AIAgentConfigInput, AICredentialProfile, AIProvider, AIReasoning } from "@/lib/api.server";

type CredentialMode = "create" | "rename" | "replace";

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

  const configuredCount = agents.filter((agent) => agent.configured).length;
  const credentialById = useMemo(() => new Map(credentials.map((item) => [item.id, item])), [credentials]);

  function refresh(message: string) {
    toast.success(message);
    router.refresh();
  }

  function openAgent(agent: AIAgentConfig) {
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
      else if (selectedCredential) result = await replaceCredentialAction(selectedCredential.id, credentialTestId);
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
    startTransition(async () => {
      const result = await testStoredCredentialAction(credential.id);
      if (result.ok) toast.success(`${credential.name} passed authentication`);
      else toast.error(result.error ?? "Credential test failed");
    });
  }

  return (
    <div className="space-y-5">
      <div className="grid gap-3 sm:grid-cols-2">
        <Card size="sm">
          <CardHeader><CardTitle>Agent readiness</CardTitle><CardDescription>{configuredCount} of {agents.length} agents configured</CardDescription></CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader><CardTitle>Credential profiles</CardTitle><CardDescription>{credentials.length} saved profile{credentials.length === 1 ? "" : "s"}; API keys are always masked</CardDescription></CardHeader>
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
        <TabsList><TabsTrigger value="agents">Agents</TabsTrigger><TabsTrigger value="credentials">Credentials</TabsTrigger></TabsList>
      </Tabs>

      {tab === "agents" ? (
        <Card>
          <CardHeader><CardTitle>Agents</CardTitle><CardDescription>Changes affect new jobs and suggestions immediately after Save. Running jobs keep their existing snapshot.</CardDescription></CardHeader>
          <CardContent>
            <Table>
              <TableHeader><TableRow><TableHead>Agent</TableHead><TableHead>Status</TableHead><TableHead>Provider</TableHead><TableHead>Credential</TableHead><TableHead>Model</TableHead><TableHead>Parameters</TableHead><TableHead className="text-right">Action</TableHead></TableRow></TableHeader>
              <TableBody>
                {agents.map((agent) => (
                  <TableRow key={agent.agent_id}>
                    <TableCell className="font-medium">{label(agent.agent_id)}</TableCell>
                    <TableCell><Badge variant={agent.configured ? "default" : "outline"}>{agent.configured ? "Configured" : "Required"}</Badge></TableCell>
                    <TableCell>{agent.provider ? label(agent.provider) : "—"}</TableCell>
                    <TableCell>{agent.credential_name || credentialById.get(agent.credential_profile_id)?.name || "—"}</TableCell>
                    <TableCell className="font-mono text-xs">{agent.model || "—"}</TableCell>
                    <TableCell className="text-xs text-muted-foreground">T {agent.temperature} · {agent.reasoning} · {agent.request_timeout_seconds}s · {agent.max_retries} retries</TableCell>
                    <TableCell className="text-right"><Button variant="outline" size="sm" onClick={() => openAgent(agent)}><Pencil /> Edit</Button></TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardHeader className="sm:grid-cols-[1fr_auto]">
            <div><CardTitle>Credentials</CardTitle><CardDescription>Provider cannot be changed after creation. Profiles cannot be deleted.</CardDescription></div>
            <Button size="sm" onClick={() => openCredential("create")}><Plus /> New credential</Button>
          </CardHeader>
          <CardContent>
            {credentials.length === 0 ? <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">No credential profiles yet.</p> : (
              <Table>
                <TableHeader><TableRow><TableHead>Name</TableHead><TableHead>Provider</TableHead><TableHead>API key</TableHead><TableHead>Updated</TableHead><TableHead className="text-right">Actions</TableHead></TableRow></TableHeader>
                <TableBody>{credentials.map((credential) => (
                  <TableRow key={credential.id}>
                    <TableCell className="font-medium">{credential.name}</TableCell><TableCell>{label(credential.provider)}</TableCell><TableCell className="font-mono text-xs">{credential.masked_api_key}</TableCell><TableCell>{new Date(credential.updated_at).toLocaleString()}</TableCell>
                    <TableCell className="space-x-1 text-right"><Button size="sm" variant="ghost" disabled={pending} onClick={() => testStored(credential)}><CheckCircle2 /> Test</Button><Button size="sm" variant="outline" onClick={() => openCredential("rename", credential)}><Pencil /> Name</Button><Button size="sm" variant="outline" onClick={() => openCredential("replace", credential)}><RefreshCw /> Replace key</Button></TableCell>
                  </TableRow>
                ))}</TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      )}

      <Sheet open={agentOpen} onOpenChange={setAgentOpen}>
        <SheetContent className="overflow-y-auto sm:max-w-md">
          <SheetHeader><SheetTitle>Edit {selectedAgent ? label(selectedAgent.agent_id) : "agent"}</SheetTitle><SheetDescription>Test the complete model and parameter set before Save.</SheetDescription></SheetHeader>
          {agentForm && <div className="px-4"><FieldGroup>
            <Field><FieldLabel>Credential profile</FieldLabel><Select value={agentForm.credential_profile_id} onValueChange={(value) => updateAgent("credential_profile_id", value ?? "")}><SelectTrigger className="w-full"><SelectValue placeholder="Select credential" /></SelectTrigger><SelectContent>{credentials.map((item) => <SelectItem key={item.id} value={item.id}>{item.name} · {label(item.provider)}</SelectItem>)}</SelectContent></Select></Field>
            <Field><FieldLabel htmlFor="agent-model">Model ID</FieldLabel><Input id="agent-model" value={agentForm.model} onChange={(event) => updateAgent("model", event.target.value)} /></Field>
            <div className="grid grid-cols-2 gap-4"><Field><FieldLabel htmlFor="temperature">Temperature</FieldLabel><Input id="temperature" type="number" min="0" max="2" step="0.1" value={agentForm.temperature} onChange={(event) => updateAgent("temperature", Number(event.target.value))} /></Field><Field><FieldLabel>Reasoning</FieldLabel><Select value={agentForm.reasoning} onValueChange={(value) => updateAgent("reasoning", value as AIReasoning)}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{REASONING.map((item) => <SelectItem key={item} value={item}>{label(item)}</SelectItem>)}</SelectContent></Select></Field></div>
            <div className="grid grid-cols-2 gap-4"><Field><FieldLabel htmlFor="timeout">Timeout (seconds)</FieldLabel><Input id="timeout" type="number" min="10" max="600" value={agentForm.request_timeout_seconds} onChange={(event) => updateAgent("request_timeout_seconds", Number(event.target.value))} /></Field><Field><FieldLabel htmlFor="retries">Max retries</FieldLabel><Input id="retries" type="number" min="0" max="5" value={agentForm.max_retries} onChange={(event) => updateAgent("max_retries", Number(event.target.value))} /></Field></div>
            {agentTestId && <Alert><CheckCircle2 /><AlertTitle>Test passed</AlertTitle><AlertDescription>This exact candidate can now be saved once.</AlertDescription></Alert>}
          </FieldGroup></div>}
          <SheetFooter className="flex-row justify-end"><Button variant="outline" disabled={pending || !agentForm?.credential_profile_id || !agentForm?.model} onClick={runAgentTest}>{pending && <Spinner />} Test</Button><Button disabled={pending || !agentTestId} onClick={saveAgent}>Save</Button></SheetFooter>
        </SheetContent>
      </Sheet>

      <Sheet open={credentialOpen} onOpenChange={setCredentialOpen}>
        <SheetContent className="sm:max-w-md">
          <SheetHeader><SheetTitle>{credentialMode === "create" ? "New credential" : credentialMode === "rename" ? "Edit credential name" : "Replace API key"}</SheetTitle><SheetDescription>{credentialMode === "replace" ? `Replace the key for ${selectedCredential?.name}. Existing agents keep the same profile.` : "Credential API keys are never returned to the browser after Save."}</SheetDescription></SheetHeader>
          <div className="px-4"><FieldGroup>
            {credentialMode !== "replace" && <Field><FieldLabel htmlFor="credential-name">Name</FieldLabel><Input id="credential-name" value={credentialName} onChange={(event) => setCredentialName(event.target.value)} /></Field>}
            {credentialMode === "create" && <Field><FieldLabel>Provider</FieldLabel><Select value={provider} onValueChange={(value) => { setProvider(value as AIProvider); setCredentialTestId(""); }}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{PROVIDERS.map((item) => <SelectItem key={item} value={item}>{label(item)}</SelectItem>)}</SelectContent></Select><FieldDescription>Provider is fixed after creation.</FieldDescription></Field>}
            {credentialMode !== "rename" && <Field><FieldLabel htmlFor="api-key">API key</FieldLabel><Input id="api-key" type="password" autoComplete="new-password" value={apiKey} onChange={(event) => { setApiKey(event.target.value); setCredentialTestId(""); }} /></Field>}
            {credentialTestId && <Alert><KeyRound /><AlertTitle>Authentication passed</AlertTitle><AlertDescription>The tested key can now be saved once.</AlertDescription></Alert>}
          </FieldGroup></div>
          <SheetFooter className="flex-row justify-end">
            {credentialMode !== "rename" && <Button variant="outline" disabled={pending || !apiKey} onClick={runCredentialTest}>{pending && <Spinner />} Test key</Button>}
            <Button disabled={pending || !credentialName && credentialMode !== "replace" || credentialMode !== "rename" && !credentialTestId} onClick={saveCredential}>Save</Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  );
}
