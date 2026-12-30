export function SiteFooter() {
  return (
    <footer className="sticky bottom-0 z-30 border-t bg-background/85 px-4 py-2.5 text-center text-xs text-muted-foreground backdrop-blur">
      Developed by{" "}
      <a
        href="https://sriramvaishnav.com"
        target="_blank"
        rel="noopener"
        className="rounded-sm font-medium text-foreground underline-offset-4 outline-none hover:text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring"
      >
        Sriram Vaishnav
      </a>
    </footer>
  )
}
