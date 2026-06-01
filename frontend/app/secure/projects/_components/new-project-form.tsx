"use client";

import { useActionState, useState, useTransition, useRef } from "react";
import Link from "next/link";
import { ArrowLeft, GitFork, Loader2 } from "lucide-react";
import { toast } from "sonner";
import { createProjectAction } from "@/app/actions/projects";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useErrorToast } from "@/hooks/use-error-toast";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

type GitHubRepo = { name: string; description: string | null; html_url: string; pushed_at: string };

function parseGitHubInput(input: string): { owner: string; repo: string } | null {
  const clean = input
    .trim()
    .replace(/^https?:\/\/github\.com\//, "")
    .replace(/\.git$/, "")
    .replace(/\/$/, "");
  const parts = clean.split("/");
  if (parts.length >= 2 && parts[0] && parts[1]) return { owner: parts[0], repo: parts[1] };
  return null;
}

export function NewProjectForm() {
  const [state, action, pending] = useActionState(createProjectAction, {});
  const currentYear = String(new Date().getFullYear());
  const statusRef = useRef<HTMLInputElement>(null);
  useErrorToast(state.error);

  const [githubInput, setGithubInput] = useState("");
  const [fetchError, setFetchError] = useState("");
  const [isFetching, startFetching] = useTransition();

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [href, setHref] = useState("");
  const [year, setYear] = useState(currentYear);

  function handleFetchGitHub() {
    const parsed = parseGitHubInput(githubInput);
    if (!parsed) {
      setFetchError("Enter a valid GitHub URL or owner/repo.");
      toast.error("Enter a valid GitHub URL or owner/repo.");
      return;
    }
    setFetchError("");
    startFetching(async () => {
      try {
        const res = await fetch(`https://api.github.com/repos/${parsed.owner}/${parsed.repo}`);
        if (!res.ok) throw new Error("Repository not found.");
        const data: GitHubRepo = await res.json();
        setName(data.name);
        setDescription(data.description ?? "");
        setHref(data.html_url);
        setYear(new Date(data.pushed_at).getFullYear().toString());
        toast.success("Repository details imported");
      } catch (e) {
        const message = e instanceof Error ? e.message : "Failed to fetch repository.";
        setFetchError(message);
        toast.error(message);
      }
    });
  }

  return (
    <section>
      <Link
        href="/secure/projects"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <h2 className="mt-4 text-lg font-medium text-foreground">New project</h2>

      {/* GitHub fetch */}
      <div className="mt-6 rounded-lg border border-border bg-muted/30 p-4">
        <p className="mb-3 font-mono text-xs uppercase tracking-wider text-muted-foreground">Import from GitHub</p>
        <div className="flex flex-col gap-2 sm:flex-row">
          <Input
            placeholder="https://github.com/owner/repo  or  owner/repo"
            value={githubInput}
            onChange={(e) => setGithubInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && (e.preventDefault(), handleFetchGitHub())}
            className="font-mono text-sm sm:flex-1"
          />
          <Button type="button" variant="outline" onClick={handleFetchGitHub} disabled={isFetching || !githubInput.trim()} className="w-full sm:w-auto">
            {isFetching ? <Loader2 size={14} className="animate-spin" /> : <GitFork size={14} />}
            <span className="ml-1.5">{isFetching ? "Fetching…" : "Fetch"}</span>
          </Button>
        </div>
        {fetchError && <p className="mt-2 text-xs text-destructive">{fetchError}</p>}
      </div>

      <form action={action} className="mt-5 space-y-5">
        <input type="hidden" name="status" ref={statusRef} defaultValue="draft" />
        <Field label="Name *">
          <Input name="name" required value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Description">
          <Textarea name="description" rows={3} value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Field label="GitHub URL">
            <Input type="url" name="href" placeholder="https://github.com/…" value={href} onChange={(e) => setHref(e.target.value)} />
          </Field>
          <Field label="Year">
            <Input name="year" value={year} onChange={(e) => setYear(e.target.value)} />
          </Field>
        </div>
        <Field label="Demo URL">
          <Input type="url" name="demo_href" placeholder="https://…  (optional)" />
        </Field>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex flex-col gap-2 pt-2 sm:flex-row">
          <Button
            type="submit"
            variant="outline"
            className="w-full sm:w-auto"
            disabled={pending}
            onClick={() => {
              if (statusRef.current) statusRef.current.value = "draft";
            }}>
            {pending ? "Saving…" : "Save as draft"}
          </Button>
          <Button
            type="submit"
            className="w-full sm:w-auto"
            disabled={pending}
            onClick={() => {
              if (statusRef.current) statusRef.current.value = "published";
            }}>
            {pending ? "Publishing…" : "Publish"}
          </Button>
          <Link href="/secure/projects" className={buttonVariants({ variant: "ghost", className: "w-full sm:w-auto" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
