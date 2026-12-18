const FILTERS = [
  { id: "all", label: "All transfers" },
  { id: "downloading", label: "Active" },
  { id: "paused", label: "Paused" },
  { id: "completed", label: "Completed" },
];

export function Sidebar({ filter, counts, onFilterChange }) {
  return (
    <aside className="w-44 shrink-0 bg-[#151619] border-r border-[#26292E] p-2.5 flex flex-col justify-between">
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
                  ? "bg-[#22252A] text-[#F3F4F6]"
                  : "text-[#9CA3AF] hover:text-[#F3F4F6] hover:bg-[#1E2024]"
              }`}
            >
              <span>{item.label}</span>
              <span className={`tabular-nums text-[11px] ${active ? "text-[#9CA3AF]" : "text-[#6B7280]"}`}>
                {counts[item.id] ?? 0}
              </span>
            </button>
          );
        })}
      </nav>

      <div className="px-2 py-2 border-t border-[#23262B] text-[11px] text-[#6B7280] leading-relaxed">
        Right-click any link in Chrome, Edge, or Brave to send it here.
      </div>
    </aside>
  );
}
