export type ActionToast = {
  type: "success" | "error" | "info";
  message: string;
  description?: string;
};
