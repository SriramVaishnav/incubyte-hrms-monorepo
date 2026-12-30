import { cn } from "@/lib/utils"

export function Logo({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        "flex items-center gap-2 text-sm font-semibold tracking-tight",
        className
      )}
    >
      <svg viewBox="0 0 24 24" className="size-6" aria-hidden="true">
        <rect width="24" height="24" rx="6" className="fill-primary" />
        <path
          d="M7 17v-4M12 17V7M17 17v-7"
          strokeWidth="2.5"
          strokeLinecap="round"
          className="stroke-primary-foreground"
        />
      </svg>
      ACME HRMS
    </span>
  )
}
