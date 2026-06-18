import { cn } from "@/lib/utils";
import { type ButtonHTMLAttributes, forwardRef } from "react";

export const Button = forwardRef<HTMLButtonElement, ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "default" | "outline" }>(
  ({ className, variant = "default", ...props }, ref) => (
    <button
      ref={ref}
      className={cn(
        "inline-flex items-center justify-center rounded-md px-4 py-2 text-sm font-medium transition-colors",
        variant === "default" && "bg-sky-500 text-slate-950 hover:bg-sky-400",
        variant === "outline" && "border border-slate-700 bg-transparent hover:bg-slate-800",
        className
      )}
      {...props}
    />
  )
);
Button.displayName = "Button";
