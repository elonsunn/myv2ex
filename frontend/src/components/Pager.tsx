interface PagerProps {
  page: number;
  hasNext: boolean;
  onChange: (page: number) => void;
}

// Simple Prev / Next pagination control.
export function Pager({ page, hasNext, onChange }: PagerProps) {
  if (page <= 1 && !hasNext) return null;
  return (
    <div className="pager">
      <button
        className="btn secondary"
        disabled={page <= 1}
        onClick={() => onChange(page - 1)}
      >
        ← Prev
      </button>
      <span className="muted" style={{ alignSelf: 'center' }}>
        Page {page}
      </span>
      <button
        className="btn secondary"
        disabled={!hasNext}
        onClick={() => onChange(page + 1)}
      >
        Next →
      </button>
    </div>
  );
}
