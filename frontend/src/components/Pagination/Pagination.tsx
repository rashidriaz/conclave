import "./Pagination.css";

export interface PaginationProps {
  currentPage: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}

function pageList(current: number, total: number): (number | "ellipsis")[] {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1);
  }
  const pages = new Set<number>([1, total, current, current - 1, current + 1]);
  const sorted = [...pages].filter((p) => p >= 1 && p <= total).sort((a, b) => a - b);

  const result: (number | "ellipsis")[] = [];
  let previous = 0;
  for (const page of sorted) {
    if (previous && page - previous > 1) {
      result.push("ellipsis");
    }
    result.push(page);
    previous = page;
  }
  return result;
}

export function Pagination({ currentPage, totalPages, onPageChange }: PaginationProps) {
  if (totalPages <= 1) return null;

  const pages = pageList(currentPage, totalPages);

  return (
    <nav className="pagination" aria-label="Pagination">
      <button
        type="button"
        className="pagination__nav"
        disabled={currentPage === 1}
        onClick={() => { onPageChange(currentPage - 1); }}
        aria-label="Previous page"
      >
        &lsaquo;
      </button>
      {pages.map((page, index) =>
        page === "ellipsis" ? (
          <span key={`ellipsis-${String(index)}`} className="pagination__ellipsis" aria-hidden="true">
            &hellip;
          </span>
        ) : (
          <button
            key={page}
            type="button"
            className={["pagination__page", page === currentPage ? "pagination__page--active" : ""]
              .filter(Boolean)
              .join(" ")}
            aria-current={page === currentPage ? "page" : undefined}
            aria-label={`Page ${String(page)}`}
            onClick={() => { onPageChange(page); }}
          >
            {page}
          </button>
        ),
      )}
      <button
        type="button"
        className="pagination__nav"
        disabled={currentPage === totalPages}
        onClick={() => { onPageChange(currentPage + 1); }}
        aria-label="Next page"
      >
        &rsaquo;
      </button>
    </nav>
  );
}
