"use client";

import { useActionState, useEffect, useRef, useState, type ReactNode } from "react";
import { Check, Loader2, PencilLine, RefreshCw, Sparkles, X } from "lucide-react";
import { createArticleJobAction } from "@/app/actions/article-jobs";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useErrorToast } from "@/hooks/use-error-toast";
import type { ArticleBriefSuggestion } from "@/lib/api.server";

type Language = "en" | "th";

const languageOptions: { value: Language; label: string }[] = [
  { value: "en", label: "EN" },
  { value: "th", label: "TH" },
];

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

function OptionMeta({ suggestion }: { suggestion: ArticleBriefSuggestion }) {
  const values = [suggestion.category, suggestion.reader_level, suggestion.depth, suggestion.outline_style, suggestion.content_goal].filter(Boolean);
  return (
    <div className="flex flex-wrap gap-1.5">
      {values.map((value) => (
        <Badge key={value} variant="outline" className="rounded-md font-mono text-[10px] uppercase tracking-wider">
          {value}
        </Badge>
      ))}
      {suggestion.tags.slice(0, 4).map((tag) => (
        <Badge key={tag} variant="secondary" className="rounded-md font-mono text-[10px] uppercase tracking-wider">
          {tag}
        </Badge>
      ))}
    </div>
  );
}

async function responseMessage(res: Response, fallback: string) {
  try {
    const body = await res.json();
    return body.message || fallback;
  } catch {
    return fallback;
  }
}

function isAbortError(err: unknown) {
  return err instanceof DOMException && err.name === "AbortError";
}

export function NewArticleJobForm() {
  const [state, action, generating] = useActionState(createArticleJobAction, {});
  const suggestControllerRef = useRef<AbortController | null>(null);
  const suggestRequestSeqRef = useRef(0);
  const [topic, setTopic] = useState("");
  const [language, setLanguage] = useState<Language>("en");
  const [category, setCategory] = useState("tech");
  const [instructions, setInstructions] = useState("");
  const [formVisible, setFormVisible] = useState(false);
  const [suggestions, setSuggestions] = useState<ArticleBriefSuggestion[]>([]);
  const [selectedIndex, setSelectedIndex] = useState<number | null>(null);
  const [formDirty, setFormDirty] = useState(false);
  const [suggesting, setSuggesting] = useState(false);
  const [suggestError, setSuggestError] = useState("");
  const [pendingSuggestion, setPendingSuggestion] = useState<{ suggestion: ArticleBriefSuggestion; index: number } | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
  useErrorToast(state.error);

  useEffect(() => {
    return () => {
      suggestControllerRef.current?.abort();
    };
  }, []);

  function markDirty() {
    if (formVisible) setFormDirty(true);
  }

  function changeTopic(next: string) {
    setTopic(next);
    markDirty();
  }

  function changeLanguage(next: Language) {
    setLanguage(next);
    markDirty();
  }

  function openManualForm() {
    setFormVisible(true);
    if (!category.trim()) setCategory("tech");
  }

  function applySuggestionNow(suggestion: ArticleBriefSuggestion, index: number) {
    setTopic(suggestion.topic);
    setLanguage(suggestion.language);
    setCategory(suggestion.category);
    setInstructions(suggestion.instructions);
    setSelectedIndex(index);
    setFormVisible(true);
    setFormDirty(false);
    setSuggestError("");
  }

  function applySuggestion(suggestion: ArticleBriefSuggestion, index: number) {
    if (formDirty) {
      setPendingSuggestion({ suggestion, index });
      setConfirmOpen(true);
      return;
    }
    applySuggestionNow(suggestion, index);
  }

  async function suggestBriefs() {
    const trimmedTopic = topic.trim();
    if (!trimmedTopic) return;
    suggestControllerRef.current?.abort();
    const requestSeq = suggestRequestSeqRef.current + 1;
    suggestRequestSeqRef.current = requestSeq;
    const controller = new AbortController();
    suggestControllerRef.current = controller;
    setSuggesting(true);
    setSuggestError("");
    try {
      const res = await fetch("/api/article-jobs/suggestions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        cache: "no-store",
        signal: controller.signal,
        body: JSON.stringify({ topic: trimmedTopic, language, limit: 5 }),
      });
      if (suggestRequestSeqRef.current !== requestSeq || controller.signal.aborted) return;
      if (!res.ok) {
        throw new Error(await responseMessage(res, "Could not suggest briefs."));
      }
      const body = (await res.json()) as { data?: { suggestions?: ArticleBriefSuggestion[] } };
      if (suggestRequestSeqRef.current !== requestSeq || controller.signal.aborted) return;
      const nextSuggestions = body.data?.suggestions ?? [];
      if (nextSuggestions.length < 3) {
        throw new Error("Could not suggest enough usable briefs.");
      }
      setSuggestions(nextSuggestions);
      setSelectedIndex(null);
    } catch (err) {
      if (isAbortError(err) || controller.signal.aborted || suggestRequestSeqRef.current !== requestSeq) return;
      setSuggestError(err instanceof Error ? err.message : "Could not suggest briefs.");
      setFormVisible(true);
    } finally {
      if (suggestRequestSeqRef.current === requestSeq) {
        suggestControllerRef.current = null;
        setSuggesting(false);
      }
    }
  }

  function cancelSuggestBriefs() {
    suggestRequestSeqRef.current += 1;
    suggestControllerRef.current?.abort();
    suggestControllerRef.current = null;
    setSuggesting(false);
    setSuggestError("");
  }

  const canGenerate = Boolean(formVisible && topic.trim() && category.trim() && instructions.trim());

  return (
    <form action={action} className="space-y-5 border-y border-border py-5">
      <input type="hidden" name="language" value={language} />

      <div className="grid gap-4 lg:grid-cols-[1fr_auto] lg:items-end">
        <Field label="Topic">
          <Input name="topic" required value={topic} onChange={(event) => changeTopic(event.target.value)} placeholder="NATS worker for article generation" />
        </Field>
        <Field label="Language">
          <div className="grid grid-cols-3 rounded-md border border-border p-1">
            {languageOptions.map((option) => (
              <button
                key={option.value}
                type="button"
                onClick={() => changeLanguage(option.value)}
                className={`h-7 rounded text-xs font-medium uppercase tracking-wider transition-colors ${
                  language === option.value ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-muted hover:text-foreground"
                }`}
              >
                {option.label}
              </button>
            ))}
          </div>
        </Field>
      </div>

      <div className="flex flex-col gap-2 sm:flex-row">
        <Button type="button" onClick={suggestBriefs} disabled={suggesting || !topic.trim()} className="w-full sm:w-auto">
          {suggesting ? <Loader2 size={14} className="animate-spin" /> : <Sparkles size={14} />}
          {suggestions.length > 0 ? "Suggest again" : "Suggest briefs"}
        </Button>
        {suggesting && (
          <Button type="button" variant="outline" onClick={cancelSuggestBriefs} className="w-full sm:w-auto">
            <X size={14} />
            Cancel
          </Button>
        )}
        <Button type="button" variant="outline" onClick={openManualForm} className="w-full sm:w-auto">
          <PencilLine size={14} />
          Fill manually
        </Button>
      </div>

      {suggestError && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{suggestError}</p>}

      {suggestions.length > 0 && (
        <section className="space-y-3">
          <div className="flex items-center justify-between gap-3">
            <h3 className="text-sm font-medium text-foreground">Suggested briefs</h3>
            <Button type="button" variant="ghost" size="sm" onClick={suggestBriefs} disabled={suggesting || !topic.trim()}>
              <RefreshCw size={13} />
              Refresh
            </Button>
          </div>
          <div className="grid gap-3 lg:grid-cols-2">
            {suggestions.map((suggestion, index) => {
              const selected = selectedIndex === index;
              return (
                <article key={`${suggestion.title}-${index}`} className={`rounded-md border p-4 transition-colors ${selected ? "border-primary bg-primary/5" : "border-border bg-background"}`}>
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0 space-y-1">
                      <h4 className="text-sm font-medium text-foreground">{suggestion.title}</h4>
                      <p className="line-clamp-2 text-sm text-muted-foreground">{suggestion.topic}</p>
                    </div>
                    {selected && <Check size={16} className="mt-0.5 shrink-0 text-primary" />}
                  </div>
                  {suggestion.reason && <p className="mt-3 text-sm text-muted-foreground">{suggestion.reason}</p>}
                  <div className="mt-3">
                    <OptionMeta suggestion={suggestion} />
                  </div>
                  <Button type="button" size="sm" variant={selected ? "secondary" : "outline"} onClick={() => applySuggestion(suggestion, index)} className="mt-4 w-full sm:w-auto">
                    <Check size={13} />
                    {selected ? "Selected" : "Use this"}
                  </Button>
                </article>
              );
            })}
          </div>
        </section>
      )}

      {formVisible && (
        <div className="space-y-4">
          <Field label="Category">
            <Input name="category" required value={category} onChange={(event) => { setCategory(event.target.value); markDirty(); }} />
          </Field>
          <Field label="Instructions">
            <Textarea name="instructions" required rows={7} value={instructions} onChange={(event) => { setInstructions(event.target.value); markDirty(); }} placeholder="Audience, tone, depth, outline style, must include, must avoid..." />
          </Field>
          {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}
          <Button type="submit" disabled={generating || !canGenerate} className="w-full sm:w-auto">
            <Sparkles size={14} />
            {generating ? "Starting..." : "Generate draft"}
          </Button>
        </div>
      )}

      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Replace current edits?</AlertDialogTitle>
            <AlertDialogDescription>Selecting this brief will replace the category and instructions currently in the form.</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel type="button">Cancel</AlertDialogCancel>
            <AlertDialogAction
              type="button"
              onClick={() => {
                if (pendingSuggestion) applySuggestionNow(pendingSuggestion.suggestion, pendingSuggestion.index);
                setPendingSuggestion(null);
                setConfirmOpen(false);
              }}
            >
              Replace
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </form>
  );
}
