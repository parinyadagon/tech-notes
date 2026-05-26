import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { NewSeriesForm } from "../_components/new-series-form";

export default function NewSeriesPage() {
  return (
    <section>
      <Link
        href="/secure/series"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <h2 className="mt-4 text-lg font-medium text-foreground">New series</h2>
      <NewSeriesForm />
    </section>
  );
}
