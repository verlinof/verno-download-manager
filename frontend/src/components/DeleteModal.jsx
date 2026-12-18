import { useEffect, useState } from "react";

export function DeleteModal({ item, onCancel, onConfirm }) {
  const [deleteFile, setDeleteFile] = useState(false);

  useEffect(() => {
    setDeleteFile(false);
  }, [item]);

  if (!item) return null;

  return (
    <div className="fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-labelledby="delete-title">
      <div className="w-full max-w-sm rounded-md bg-[#18191C] border border-[#2E3239] overflow-hidden shadow-2xl">
        <div className="px-4 py-2.5 border-b border-[#26292E] flex items-center justify-between bg-[#141518]">
          <h2 id="delete-title" className="text-[13px] font-semibold text-[#F3F4F6]">Remove transfer</h2>
          <button
            type="button"
            onClick={onCancel}
            aria-label="Close"
            className="cursor-pointer p-1 rounded text-[#9CA3AF] hover:text-[#F3F4F6] hover:bg-[#22252A] transition-colors duration-150"
          >
            <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M18 6 6 18M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div className="p-4 space-y-3">
          <p className="text-xs text-[#D1D5DB] leading-relaxed">
            Remove <strong className="text-[#F3F4F6] font-semibold break-all">{item.filename || item.url}</strong> from the list?
          </p>
          <label className="flex items-center gap-2 cursor-pointer text-xs text-[#D1D5DB]">
            <input
              type="checkbox"
              checked={deleteFile}
              onChange={(e) => setDeleteFile(e.target.checked)}
              className="rounded border-[#2E3239] bg-[#111214] text-red-500 focus:ring-red-500"
            />
            <span>Also delete downloaded file from disk</span>
          </label>
          <div className="pt-3 border-t border-[#26292E] flex justify-end gap-2">
            <button
              type="button"
              onClick={onCancel}
              className="cursor-pointer px-3 py-1.5 rounded hover:bg-[#22252A] text-xs font-medium text-[#9CA3AF] hover:text-[#F3F4F6] transition-colors duration-150"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={() => onConfirm(item.id, deleteFile)}
              className="cursor-pointer px-3.5 py-1.5 rounded bg-red-600 hover:bg-red-500 text-white font-medium text-xs transition-colors duration-150"
            >
              Remove
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
