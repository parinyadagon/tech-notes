"use client";

import { useEffect, useRef } from "react";
import { toast } from "sonner";

export function useErrorToast(error?: string) {
  const lastErrorRef = useRef<string | undefined>(undefined);

  useEffect(() => {
    if (!error || error === lastErrorRef.current) return;
    lastErrorRef.current = error;
    toast.error(error);
  }, [error]);
}
