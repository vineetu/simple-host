import { Skeleton } from "@kit/components/ui/skeleton";

/** PageLoading holds the shape of a page title and a list while they load. */
export function PageLoading({ label = "Loading" }: { label?: string }) {
  return (
    <div role="status" aria-label={label} className="mt-8">
      <Skeleton className="h-8 w-48" />
      <Skeleton className="mt-6 h-12" />
      <div className="mt-6 grid gap-3">
        {[0, 1, 2, 3].map((i) => (
          <Skeleton key={i} className="h-16" />
        ))}
      </div>
    </div>
  );
}
