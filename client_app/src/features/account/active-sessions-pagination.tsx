"use client";

import { useRouter } from "next/navigation";
import { Field, FieldLabel } from "@/components/ui/field";
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from "@/components/ui/pagination";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { SessionsPagination } from "@/features/auth/types";
import {
  buildManageSessionsHref,
  DEFAULT_SESSIONS_PAGE,
  SESSIONS_PAGE_SIZES,
  type SessionPageSize,
  toSessionPageSize,
} from "./manage-sessions-query";

function buildPageItems(
  page: number,
  totalPages: number,
): (number | "ellipsis")[] {
  if (totalPages <= 7) {
    return Array.from({ length: totalPages }, (_, index) => index + 1);
  }

  const windowStart = Math.max(2, page - 1);
  const windowEnd = Math.min(totalPages - 1, page + 1);
  const keptPages = new Set<number>([1, totalPages]);
  for (let current = windowStart; current <= windowEnd; current += 1) {
    keptPages.add(current);
  }

  const sortedPages = Array.from(keptPages).sort((a, b) => a - b);
  const items: (number | "ellipsis")[] = [];

  for (let index = 0; index < sortedPages.length; index += 1) {
    const current = sortedPages[index];
    const previous = sortedPages[index - 1];
    if (previous !== undefined && current - previous > 1) {
      items.push("ellipsis");
    }
    items.push(current);
  }

  return items;
}

export function ActiveSessionsPagination({
  pagination,
  page,
  limit,
}: {
  pagination: SessionsPagination;
  page: number;
  limit: SessionPageSize;
}) {
  const router = useRouter();
  const pageItems = buildPageItems(page, pagination.total_pages);

  return (
    <div className="flex flex-wrap items-center justify-between gap-4">
      <Field orientation="horizontal" className="w-fit">
        <FieldLabel htmlFor="active-sessions-page-size">
          Sessions per page
        </FieldLabel>
        <Select
          value={String(limit)}
          onValueChange={(value) => {
            const nextSize = toSessionPageSize(value ?? undefined);
            if (nextSize !== undefined && nextSize !== limit) {
              router.push(
                buildManageSessionsHref(DEFAULT_SESSIONS_PAGE, nextSize),
              );
            }
          }}
        >
          <SelectTrigger id="active-sessions-page-size" className="w-20">
            <SelectValue />
          </SelectTrigger>
          <SelectContent align="start">
            <SelectGroup>
              {SESSIONS_PAGE_SIZES.map((size) => (
                <SelectItem key={size} value={String(size)}>
                  {size}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </Field>
      <Pagination className="mx-0 w-auto">
        <PaginationContent>
          {pagination.has_prev_page ? (
            <PaginationItem>
              <PaginationPrevious
                href={buildManageSessionsHref(page - 1, limit)}
              />
            </PaginationItem>
          ) : null}
          {pageItems.map((item, index) => {
            if (item === "ellipsis") {
              const key = index === 1 ? "ellipsis-start" : "ellipsis-end";
              return (
                <PaginationItem key={key}>
                  <PaginationEllipsis />
                </PaginationItem>
              );
            }

            return (
              <PaginationItem key={item}>
                <PaginationLink
                  href={buildManageSessionsHref(item, limit)}
                  isActive={item === page}
                >
                  {item}
                </PaginationLink>
              </PaginationItem>
            );
          })}
          {pagination.has_next_page ? (
            <PaginationItem>
              <PaginationNext href={buildManageSessionsHref(page + 1, limit)} />
            </PaginationItem>
          ) : null}
        </PaginationContent>
      </Pagination>
    </div>
  );
}
