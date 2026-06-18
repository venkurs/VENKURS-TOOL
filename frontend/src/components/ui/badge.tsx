import { cn } from "@/lib/utils";

export function Badge({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <span className={cn("inline-flex rounded-full bg-sky-900/50 px-2 py-0.5 text-xs text-sky-300", className)}>
      {children}
    </span>
  );
}
