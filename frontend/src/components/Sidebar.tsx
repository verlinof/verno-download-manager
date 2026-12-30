import type { FilterKey } from "../types";

const FILTERS: ReadonlyArray<{ id: FilterKey; label: string }> = [
  { id: "all", label: "All transfers" },
  { id: "downloading", label: "Active" },
  { id: "paused", label: "Paused" },
  { id: "completed", label: "Completed" },
];

export interface SidebarProps {
  filter: FilterKey;
  counts: Record<FilterKey, number>;
  onFilterChange: (filter: FilterKey) => void;
}

export function Sidebar({ filter, counts, onFilterChange }: SidebarProps) {
  return (
    <aside className="w-44 shrink-0 bg-[var(--bg-mist)] border-r border-[var(--border-hairline)] p-2.5 flex flex-col justify-between">
      <nav aria-label="Download filters" className="space-y-0.5">
        {FILTERS.map((item) => {
          const active = filter === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => onFilterChange(item.id)}
              className={`w-full cursor-pointer flex items-center justify-between px-2.5 py-1.5 rounded text-xs font-medium transition-colors duration-150 ${
                active
                  ? "bg-[var(--accent-soft)] text-[var(--accent-soft-text)]"
                  : "text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
              }`}
            >
              <span>{item.label}</span>
              <span
                className={`tabular-nums text-[11px] ${
                  active ? "text-[var(--accent-soft-text)]" : "text-[var(--text-muted)]"
                }`}
              >
                {counts[item.id] ?? 0}
              </span>
            </button>
          );
        })}
      </nav>

      <div className="px-2 py-2 border-t border-[var(--border-hairline)] text-[11px] text-[var(--text-muted)] leading-relaxed">
        Right-click any link in Chrome, Edge, or Brave to send it here.
      </div>
    </aside>
  );
}
